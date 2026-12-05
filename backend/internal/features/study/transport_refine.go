package study

import (
	"errors"
	"net/http"
	"strings"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
)

func (a *handler) registerRefine(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/refine/skills", a.refineSkills)
	mux.HandleFunc("GET /api/refine/skills/{id}/questions", a.refineQuestions)
	mux.HandleFunc("POST /api/admin/refine/skills", a.createRefineSkill)
	mux.HandleFunc("POST /api/admin/refine/skills/{id}/questions", a.createRefineQuestion)
}

func (a *handler) refineSkills(w http.ResponseWriter, r *http.Request) {
	skills, err := a.service.refineSkills(r.Context())
	if err != nil {
		httpx.Fail(w, err, "list refine skills")
		return
	}
	httpx.JSON(w, http.StatusOK, skills)
}

func (a *handler) refineQuestions(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	questions, err := a.service.refineQuestions(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err, "list refine questions")
		return
	}
	httpx.JSON(w, http.StatusOK, questions)
}

func (a *handler) createRefineSkill(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		httpx.BadRequest(w, "skill name is required")
		return
	}
	skill := domain.RefineSkill{Name: name}
	if err := a.service.createRefineSkill(r.Context(), &skill); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			httpx.JSON(w, http.StatusConflict, map[string]string{"error": "a skill with this name already exists"})
			return
		}
		httpx.Fail(w, err, "create refine skill")
		return
	}
	httpx.JSON(w, http.StatusCreated, skill)
}

func (a *handler) createRefineQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Prompt      string `json:"prompt"`
		Language    string `json:"language"`
		Answer      string `json:"answer"`
		StarterCode string `json:"starterCode"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Prompt = strings.TrimSpace(in.Prompt)
	if in.Prompt == "" || strings.TrimSpace(in.Answer) == "" {
		httpx.BadRequest(w, "prompt and code answer are required")
		return
	}
	switch in.Language {
	case "go", "java", "sql":
	default:
		httpx.BadRequest(w, "language must be go, java or sql")
		return
	}
	question := domain.RefineQuestion{
		Prompt:      in.Prompt,
		Language:    in.Language,
		Answer:      in.Answer,
		StarterCode: in.StarterCode,
	}
	if err := a.service.createRefineQuestion(r.Context(), id, &question); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "skill not found"})
			return
		}
		httpx.Fail(w, err, "create refine question")
		return
	}
	httpx.JSON(w, http.StatusCreated, question)
}
