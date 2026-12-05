package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/app/interview-prep/internal/store"
)

func badRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

// saveFail maps store errors from admin writes to responses.
func saveFail(w http.ResponseWriter, err error, what string) {
	var ref store.ErrBadReference
	switch {
	case errors.As(err, &ref):
		badRequest(w, err.Error())
	case errors.Is(err, store.ErrInUse):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "still in use by tasks or categories; remove those first"})
	case errors.Is(err, store.ErrDuplicate):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "already exists (duplicate number or slug)"})
	default:
		fail(w, err, what)
	}
}

func slugOf(w http.ResponseWriter, r *http.Request) (string, bool) {
	slug := r.PathValue("slug")
	if err := checkSlug("", slug); err != nil {
		badRequest(w, "invalid slug")
		return "", false
	}
	return slug, true
}

// ---- sections / categories / companies

func (a *API) adminPutSection(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.Section
	if !decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := a.store.SaveSection(r.Context(), in); err != nil {
		saveFail(w, err, "save section")
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (a *API) adminPutCategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.Category
	if !decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := checkSlug("section", in.Section); err != nil {
		badRequest(w, err.Error())
		return
	}
	if len(in.Glyph) > 12 || len(in.JP) > 24 || len(in.Color) > 60 {
		badRequest(w, "glyph, jp or color is too long")
		return
	}
	if in.Color == "" {
		in.Color = "var(--cyan)"
	}
	if err := a.store.SaveCategory(r.Context(), in); err != nil {
		saveFail(w, err, "save category")
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func inlineTaxonomyInput(w http.ResponseWriter, r *http.Request, kind string) (name, slug string, ok bool) {
	var in struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if !decode(w, r, &in) {
		return "", "", false
	}
	in.Name = strings.TrimSpace(in.Name)
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return "", "", false
	}
	if strings.ContainsRune(in.Name, '\x00') {
		badRequest(w, "name contains a null character")
		return "", "", false
	}
	// Leave room for a numeric suffix if the suggested slug is taken.
	baseSlug := strings.TrimRight(in.Slug[:min(len(in.Slug), maxSlugLen-20)], "-")
	if err := checkSlug(kind, baseSlug); err != nil {
		badRequest(w, err.Error())
		return "", "", false
	}
	return in.Name, baseSlug, true
}

func (a *API) adminCreateCompany(w http.ResponseWriter, r *http.Request) {
	name, slug, ok := inlineTaxonomyInput(w, r, "company")
	if !ok {
		return
	}
	company, err := a.store.FindOrCreateCompany(r.Context(), name, slug)
	if err != nil {
		saveFail(w, err, "create company")
		return
	}
	writeJSON(w, http.StatusOK, company)
}

func (a *API) adminPutCompany(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.Company
	if !decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return
	}
	in.Description = strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(in.Description) > 2000 {
		badRequest(w, "description is too long (max 2000 characters)")
		return
	}
	if in.Tone == "" {
		in.Tone = "neon-violet"
	}
	if !toneRe.MatchString(in.Tone) {
		badRequest(w, "tone must be a neon-* class")
		return
	}
	if err := a.store.SaveCompany(r.Context(), in); err != nil {
		saveFail(w, err, "save company")
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (a *API) adminDeleter(del func(ctx context.Context, slug string) error, what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug, ok := slugOf(w, r)
		if !ok {
			return
		}
		if err := del(r.Context(), slug); err != nil {
			saveFail(w, err, what)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---- tasks

func (a *API) adminCreateTask(w http.ResponseWriter, r *http.Request) {
	var in store.Task
	if !decode(w, r, &in) {
		return
	}
	// Leave room for a dash and numeric suffix if the suggested slug is taken.
	in.Slug = strings.TrimRight(in.Slug[:min(len(in.Slug), maxSlugLen-20)], "-")
	in.Number = 0
	if err := validateTask(&in); err != nil {
		badRequest(w, err.Error())
		return
	}
	slug, err := a.store.CreateTask(r.Context(), in)
	if err != nil {
		saveFail(w, err, "create task")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"slug": slug})
}

func (a *API) adminPutTask(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.Task
	if !decode(w, r, &in) {
		return
	}
	if in.Slug != "" && in.Slug != slug {
		badRequest(w, "slug in the body does not match the URL")
		return
	}
	in.Slug = slug
	if err := validateTask(&in); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := a.store.SaveTask(r.Context(), in); err != nil {
		saveFail(w, err, "save task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- articles

func (a *API) adminPutArticle(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.Article
	if !decode(w, r, &in) {
		return
	}
	if in.Slug != "" && in.Slug != slug {
		badRequest(w, "slug in the body does not match the URL")
		return
	}
	in.Slug = slug
	if err := validateArticle(&in); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := a.store.SaveArticle(r.Context(), in); err != nil {
		saveFail(w, err, "save article")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- questions

func (a *API) adminCreateQuestionCategory(w http.ResponseWriter, r *http.Request) {
	name, slug, ok := inlineTaxonomyInput(w, r, "question category")
	if !ok {
		return
	}
	// These slugs represent virtual categories in the question list.
	if slug == "all" || slug == store.UncategorizedSlug {
		slug += "-category"
	}
	category, err := a.store.FindOrCreateQuestionCategory(r.Context(), name, slug)
	if err != nil {
		saveFail(w, err, "create question category")
		return
	}
	writeJSON(w, http.StatusOK, category)
}

func (a *API) adminPutQuestionCategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.QuestionCategory
	if !decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := a.store.SaveQuestionCategory(r.Context(), in); err != nil {
		saveFail(w, err, "save question category")
		return
	}
	writeJSON(w, http.StatusOK, in)
}

// Route segments reserved for the implicit pages /questions/{category}/all and /questions/{category}/other.
func (a *API) adminPutQuestionSubcategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in store.QuestionSubcategory
	if !decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if slug == "all" || slug == "other" {
		badRequest(w, `"all" and "other" are reserved`)
		return
	}
	if err := checkText("name", in.Name, 60); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := checkSlug("category", in.Category); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := a.store.SaveQuestionSubcategory(r.Context(), in); err != nil {
		saveFail(w, err, "save question subcategory")
		return
	}
	writeJSON(w, http.StatusOK, in)
}

// adminSaveQuestion creates (POST) or replaces (PUT /{id}) a question and returns it with its id.
func (a *API) adminSaveQuestion(w http.ResponseWriter, r *http.Request) {
	var in store.Question
	if !decode(w, r, &in) {
		return
	}
	in.ID = 0
	if r.Method == http.MethodPut {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		in.ID = id
	}
	if err := validateQuestion(&in); err != nil {
		badRequest(w, err.Error())
		return
	}
	saved, err := a.store.SaveQuestion(r.Context(), in)
	if err != nil {
		saveFail(w, err, "save question")
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// adminSaveQuiz creates (POST) or replaces (PUT /{id}) a quiz and returns it with its id.
func (a *API) adminSaveQuiz(w http.ResponseWriter, r *http.Request) {
	var in store.Quiz
	if !decode(w, r, &in) {
		return
	}
	in.ID = 0
	if r.Method == http.MethodPut {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		in.ID = id
	}
	if err := validateQuiz(&in); err != nil {
		badRequest(w, err.Error())
		return
	}
	saved, err := a.store.SaveQuiz(r.Context(), in)
	if err != nil {
		saveFail(w, err, "save quiz")
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (a *API) adminDeleteQuiz(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.store.DeleteQuiz(r.Context(), id); err != nil {
		saveFail(w, err, "delete quiz")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) adminDeleteQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.store.DeleteQuestion(r.Context(), id); err != nil {
		saveFail(w, err, "delete question")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) adminMoveTasks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Slugs []string `json:"slugs"`
		From  string   `json:"from"`
		To    string   `json:"to"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := checkSlug("source category", in.From); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := checkSlug("destination category", in.To); err != nil {
		badRequest(w, err.Error())
		return
	}
	if len(in.Slugs) == 0 || in.From == in.To {
		badRequest(w, "select tasks and a different destination category")
		return
	}
	seen := make(map[string]bool, len(in.Slugs))
	for _, slug := range in.Slugs {
		if err := checkSlug("task", slug); err != nil {
			badRequest(w, err.Error())
			return
		}
		if seen[slug] {
			badRequest(w, "duplicate task slug")
			return
		}
		seen[slug] = true
	}
	if err := a.store.MoveTasksToCategory(r.Context(), in.Slugs, in.From, in.To); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "one or more tasks are no longer in this category"})
			return
		}
		saveFail(w, err, "move tasks")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) registerAdminContent(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/question-categories", a.adminCreateQuestionCategory)
	mux.HandleFunc("PUT /api/admin/question-categories/{slug}", a.adminPutQuestionCategory)
	mux.HandleFunc("DELETE /api/admin/question-categories/{slug}", a.adminDeleter(a.store.DeleteQuestionCategory, "delete question category"))
	mux.HandleFunc("PUT /api/admin/question-subcategories/{slug}", a.adminPutQuestionSubcategory)
	mux.HandleFunc("DELETE /api/admin/question-subcategories/{slug}", a.adminDeleter(a.store.DeleteQuestionSubcategory, "delete question subcategory"))
	mux.HandleFunc("POST /api/admin/questions", a.adminSaveQuestion)
	mux.HandleFunc("PUT /api/admin/questions/{id}", a.adminSaveQuestion)
	mux.HandleFunc("DELETE /api/admin/questions/{id}", a.adminDeleteQuestion)
	mux.HandleFunc("POST /api/admin/quizzes", a.adminSaveQuiz)
	mux.HandleFunc("PUT /api/admin/quizzes/{id}", a.adminSaveQuiz)
	mux.HandleFunc("DELETE /api/admin/quizzes/{id}", a.adminDeleteQuiz)
	mux.HandleFunc("PUT /api/admin/sections/{slug}", a.adminPutSection)
	mux.HandleFunc("PUT /api/admin/categories/{slug}", a.adminPutCategory)
	mux.HandleFunc("POST /api/admin/companies", a.adminCreateCompany)
	mux.HandleFunc("PUT /api/admin/companies/{slug}", a.adminPutCompany)
	mux.HandleFunc("PUT /api/admin/sources/{slug}", a.adminPutSource)
	mux.HandleFunc("PUT /api/admin/sources/{slug}/icon", a.adminPutSourceIcon)
	mux.HandleFunc("DELETE /api/admin/sources/{slug}/icon", a.adminDeleteSourceIcon)
	mux.HandleFunc("DELETE /api/admin/sources/{slug}", a.adminDeleter(a.store.DeleteSource, "delete source"))
	mux.HandleFunc("POST /api/admin/tasks", a.adminCreateTask)
	mux.HandleFunc("POST /api/admin/tasks/move-category", a.adminMoveTasks)
	mux.HandleFunc("PUT /api/admin/tasks/{slug}", a.adminPutTask)
	mux.HandleFunc("PUT /api/admin/articles/{slug}", a.adminPutArticle)
	mux.HandleFunc("DELETE /api/admin/sections/{slug}", a.adminDeleter(a.store.DeleteSection, "delete section"))
	mux.HandleFunc("DELETE /api/admin/categories/{slug}", a.adminDeleter(a.store.DeleteCategory, "delete category"))
	mux.HandleFunc("DELETE /api/admin/companies/{slug}", a.adminDeleter(a.store.DeleteCompany, "delete company"))
	mux.HandleFunc("DELETE /api/admin/tasks/{slug}", a.adminDeleter(a.store.DeleteTask, "delete task"))
	mux.HandleFunc("DELETE /api/admin/articles/{slug}", a.adminDeleter(a.store.DeleteArticle, "delete article"))
}
