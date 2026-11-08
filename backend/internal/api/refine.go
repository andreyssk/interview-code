package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/app/interview-prep/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

func (a *API) registerRefine(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/refine/skills", a.refineSkills)
	mux.HandleFunc("GET /api/refine/skills/{id}/questions", a.refineQuestions)
	mux.HandleFunc("POST /api/admin/refine/skills", a.createRefineSkill)
	mux.HandleFunc("POST /api/admin/refine/skills/{id}/questions", a.createRefineQuestion)
}

func (a *API) refineSkills(w http.ResponseWriter, r *http.Request) {
	skills, err := a.store.RefineSkills(r.Context())
	if err != nil {
		fail(w, err, "list refine skills")
		return
	}
	writeJSON(w, http.StatusOK, skills)
}

func (a *API) refineQuestions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	questions, err := a.store.RefineQuestions(r.Context(), id)
	if err != nil {
		fail(w, err, "list refine questions")
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

func (a *API) createRefineSkill(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		badRequest(w, "skill name is required")
		return
	}
	skill := store.RefineSkill{Name: name}
	if err := a.store.CreateRefineSkill(r.Context(), &skill); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "a skill with this name already exists"})
			return
		}
		fail(w, err, "create refine skill")
		return
	}
	writeJSON(w, http.StatusCreated, skill)
}

func (a *API) createRefineQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Prompt      string `json:"prompt"`
		Language    string `json:"language"`
		Answer      string `json:"answer"`
		StarterCode string `json:"starterCode"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Prompt = strings.TrimSpace(in.Prompt)
	if in.Prompt == "" || strings.TrimSpace(in.Answer) == "" {
		badRequest(w, "prompt and code answer are required")
		return
	}
	switch in.Language {
	case "go", "java", "sql":
	default:
		badRequest(w, "language must be go, java or sql")
		return
	}
	question := store.RefineQuestion{
		Prompt:      in.Prompt,
		Language:    in.Language,
		Answer:      in.Answer,
		StarterCode: in.StarterCode,
	}
	if err := a.store.CreateRefineQuestion(r.Context(), id, &question); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "skill not found"})
			return
		}
		fail(w, err, "create refine question")
		return
	}
	writeJSON(w, http.StatusCreated, question)
}
