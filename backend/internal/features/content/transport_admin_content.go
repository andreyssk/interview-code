package content

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/validation"
)

// saveFail maps store errors from admin writes to responses.
func saveFail(w http.ResponseWriter, err error, what string) {
	var ref domain.ErrBadReference
	switch {
	case errors.As(err, &ref):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, domain.ErrInUse):
		httpx.JSON(w, http.StatusConflict, map[string]string{"error": "still in use by tasks or categories; remove those first"})
	case errors.Is(err, domain.ErrDuplicate):
		httpx.JSON(w, http.StatusConflict, map[string]string{"error": "already exists (duplicate number or slug)"})
	default:
		httpx.Fail(w, err, what)
	}
}

func slugOf(w http.ResponseWriter, r *http.Request) (string, bool) {
	slug := r.PathValue("slug")
	if err := validation.Slug("", slug); err != nil {
		httpx.BadRequest(w, "invalid slug")
		return "", false
	}
	return slug, true
}

// ---- sections / categories / companies

func (a *handler) adminPutSection(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.Section
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := a.service.saveSection(r.Context(), in); err != nil {
		saveFail(w, err, "save section")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func (a *handler) adminPutCategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.Category
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := validation.Slug("section", in.Section); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if len(in.Glyph) > 12 || len(in.JP) > 24 || len(in.Color) > 60 {
		httpx.BadRequest(w, "glyph, jp or color is too long")
		return
	}
	if in.Color == "" {
		in.Color = "var(--cyan)"
	}
	if err := a.service.saveCategory(r.Context(), in); err != nil {
		saveFail(w, err, "save category")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func inlineTaxonomyInput(w http.ResponseWriter, r *http.Request, kind string) (name, slug string, ok bool) {
	var in struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if !httpx.Decode(w, r, &in) {
		return "", "", false
	}
	in.Name = strings.TrimSpace(in.Name)
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return "", "", false
	}
	if strings.ContainsRune(in.Name, '\x00') {
		httpx.BadRequest(w, "name contains a null character")
		return "", "", false
	}
	// Leave room for a numeric suffix if the suggested slug is taken.
	baseSlug := strings.TrimRight(in.Slug[:min(len(in.Slug), validation.MaxSlugLength-20)], "-")
	if err := validation.Slug(kind, baseSlug); err != nil {
		httpx.BadRequest(w, err.Error())
		return "", "", false
	}
	return in.Name, baseSlug, true
}

func (a *handler) adminCreateCompany(w http.ResponseWriter, r *http.Request) {
	name, slug, ok := inlineTaxonomyInput(w, r, "company")
	if !ok {
		return
	}
	company, err := a.service.findOrCreateCompany(r.Context(), name, slug)
	if err != nil {
		saveFail(w, err, "create company")
		return
	}
	httpx.JSON(w, http.StatusOK, company)
}

func (a *handler) adminPutCompany(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.Company
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	in.Description = strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(in.Description) > 2000 {
		httpx.BadRequest(w, "description is too long (max 2000 characters)")
		return
	}
	if in.Tone == "" {
		in.Tone = "neon-violet"
	}
	if !toneRe.MatchString(in.Tone) {
		httpx.BadRequest(w, "tone must be a neon-* class")
		return
	}
	if err := a.service.saveCompany(r.Context(), in); err != nil {
		saveFail(w, err, "save company")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func (a *handler) adminDeleter(del func(ctx context.Context, slug string) error, what string) http.HandlerFunc {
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

func (a *handler) adminCreateTask(w http.ResponseWriter, r *http.Request) {
	var in domain.Task
	if !httpx.Decode(w, r, &in) {
		return
	}
	slug, err := a.service.createTask(r.Context(), in)
	if err != nil {
		saveFail(w, err, "create task")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"slug": slug})
}

func (a *handler) adminPutTask(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.Task
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Slug != "" && in.Slug != slug {
		httpx.BadRequest(w, "slug in the body does not match the URL")
		return
	}
	in.Slug = slug
	if err := a.service.saveTask(r.Context(), in); err != nil {
		saveFail(w, err, "save task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- articles

func (a *handler) adminPutArticle(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.Article
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Slug != "" && in.Slug != slug {
		httpx.BadRequest(w, "slug in the body does not match the URL")
		return
	}
	in.Slug = slug
	if err := a.service.saveArticle(r.Context(), in); err != nil {
		saveFail(w, err, "save article")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- questions

func (a *handler) adminCreateQuestionCategory(w http.ResponseWriter, r *http.Request) {
	name, slug, ok := inlineTaxonomyInput(w, r, "question category")
	if !ok {
		return
	}
	// These slugs represent virtual categories in the question list.
	if slug == "all" || slug == domain.UncategorizedSlug {
		slug += "-category"
	}
	category, err := a.service.findOrCreateQuestionCategory(r.Context(), name, slug)
	if err != nil {
		saveFail(w, err, "create question category")
		return
	}
	httpx.JSON(w, http.StatusOK, category)
}

func (a *handler) adminPutQuestionCategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.QuestionCategory
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := a.service.saveQuestionCategory(r.Context(), in); err != nil {
		saveFail(w, err, "save question category")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

// Route segments reserved for the implicit pages /questions/{category}/all and /questions/{category}/other.
func (a *handler) adminPutQuestionSubcategory(w http.ResponseWriter, r *http.Request) {
	slug, ok := slugOf(w, r)
	if !ok {
		return
	}
	var in domain.QuestionSubcategory
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = slug, strings.TrimSpace(in.Name)
	if slug == "all" || slug == "other" {
		httpx.BadRequest(w, `"all" and "other" are reserved`)
		return
	}
	if err := validation.Text("name", in.Name, 60); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := validation.Slug("category", in.Category); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := a.service.saveQuestionSubcategory(r.Context(), in); err != nil {
		saveFail(w, err, "save question subcategory")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

// adminSaveQuestion creates (POST) or replaces (PUT /{id}) a question and returns it with its id.
func (a *handler) adminSaveQuestion(w http.ResponseWriter, r *http.Request) {
	var in domain.Question
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.ID = 0
	if r.Method == http.MethodPut {
		id, ok := httpx.PathID(w, r, "id")
		if !ok {
			return
		}
		in.ID = id
	}
	saved, err := a.service.saveQuestion(r.Context(), in)
	if err != nil {
		saveFail(w, err, "save question")
		return
	}
	httpx.JSON(w, http.StatusOK, saved)
}

// adminSaveQuiz creates (POST) or replaces (PUT /{id}) a quiz and returns it with its id.
func (a *handler) adminSaveQuiz(w http.ResponseWriter, r *http.Request) {
	var in domain.Quiz
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.ID = 0
	if r.Method == http.MethodPut {
		id, ok := httpx.PathID(w, r, "id")
		if !ok {
			return
		}
		in.ID = id
	}
	saved, err := a.service.saveQuiz(r.Context(), in)
	if err != nil {
		saveFail(w, err, "save quiz")
		return
	}
	httpx.JSON(w, http.StatusOK, saved)
}

func (a *handler) adminDeleteQuiz(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.service.deleteQuiz(r.Context(), id); err != nil {
		saveFail(w, err, "delete quiz")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) adminDeleteQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.service.deleteQuestion(r.Context(), id); err != nil {
		saveFail(w, err, "delete question")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) adminMoveTasks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Slugs []string `json:"slugs"`
		From  string   `json:"from"`
		To    string   `json:"to"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := validation.Slug("source category", in.From); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if err := validation.Slug("destination category", in.To); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	if len(in.Slugs) == 0 || in.From == in.To {
		httpx.BadRequest(w, "select tasks and a different destination category")
		return
	}
	seen := make(map[string]bool, len(in.Slugs))
	for _, slug := range in.Slugs {
		if err := validation.Slug("task", slug); err != nil {
			httpx.BadRequest(w, err.Error())
			return
		}
		if seen[slug] {
			httpx.BadRequest(w, "duplicate task slug")
			return
		}
		seen[slug] = true
	}
	if err := a.service.moveTasksToCategory(r.Context(), in.Slugs, in.From, in.To); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.JSON(w, http.StatusConflict, map[string]string{"error": "one or more tasks are no longer in this category"})
			return
		}
		saveFail(w, err, "move tasks")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) registerAdminContent(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/question-categories", a.adminCreateQuestionCategory)
	mux.HandleFunc("PUT /api/admin/question-categories/{slug}", a.adminPutQuestionCategory)
	mux.HandleFunc("DELETE /api/admin/question-categories/{slug}", a.adminDeleter(a.service.deleteQuestionCategory, "delete question category"))
	mux.HandleFunc("PUT /api/admin/question-subcategories/{slug}", a.adminPutQuestionSubcategory)
	mux.HandleFunc("DELETE /api/admin/question-subcategories/{slug}", a.adminDeleter(a.service.deleteQuestionSubcategory, "delete question subcategory"))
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
	mux.HandleFunc("DELETE /api/admin/sources/{slug}", a.adminDeleter(a.service.deleteSource, "delete source"))
	mux.HandleFunc("POST /api/admin/tasks", a.adminCreateTask)
	mux.HandleFunc("POST /api/admin/tasks/move-category", a.adminMoveTasks)
	mux.HandleFunc("PUT /api/admin/tasks/{slug}", a.adminPutTask)
	mux.HandleFunc("PUT /api/admin/articles/{slug}", a.adminPutArticle)
	mux.HandleFunc("DELETE /api/admin/sections/{slug}", a.adminDeleter(a.service.deleteSection, "delete section"))
	mux.HandleFunc("DELETE /api/admin/categories/{slug}", a.adminDeleter(a.service.deleteCategory, "delete category"))
	mux.HandleFunc("DELETE /api/admin/companies/{slug}", a.adminDeleter(a.service.deleteCompany, "delete company"))
	mux.HandleFunc("DELETE /api/admin/tasks/{slug}", a.adminDeleter(a.service.deleteTask, "delete task"))
	mux.HandleFunc("DELETE /api/admin/articles/{slug}", a.adminDeleter(a.service.deleteArticle, "delete article"))
}
