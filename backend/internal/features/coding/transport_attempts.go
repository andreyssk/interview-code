package coding

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/core/validation"
)

func (a *handler) stats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.service.stats(r.Context(), middleware.CurrentUser(r).ID)
	if err != nil {
		log.Printf("stats: %v", err)
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	httpx.JSON(w, http.StatusOK, stats)
}

func (a *handler) manualSolve(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" || len(slug) > validation.MaxSlugLength {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid slug"})
		return
	}
	var in struct {
		Language string `json:"language"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Language != "go" && in.Language != "java" && in.Language != "sql" {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "language must be go, java or sql"})
		return
	}
	err := a.service.addManualSolve(r.Context(), middleware.CurrentUser(r).ID, slug, in.Language)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "task unavailable for manual solving in this language"})
		return
	}
	if err != nil {
		httpx.Fail(w, err, "record manual solve")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) attempts(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" || len(slug) > validation.MaxSlugLength {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid slug"})
		return
	}
	limit := 50
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 200 {
		limit = n
	}
	list, err := a.service.attempts(r.Context(), middleware.CurrentUser(r).ID, slug, limit)
	if err != nil {
		log.Printf("attempts: %v", err)
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (a *handler) deleteAttempt(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	switch err := a.service.deleteAttempt(r.Context(), middleware.CurrentUser(r).ID, id); {
	case errors.Is(err, domain.ErrNotFound):
		httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case err != nil:
		log.Printf("delete attempt: %v", err)
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *handler) clearSolveTime(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	switch err := a.service.clearSolveTime(r.Context(), middleware.CurrentUser(r).ID, id); {
	case errors.Is(err, domain.ErrNotFound):
		httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case err != nil:
		log.Printf("clear solve time: %v", err)
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// saveSolution stores the user's code as a "saved" attempt without running it: for tasks that have no tests yet and for
// languages that cannot be run. It is not a pass or a failure and does not touch the timer.
func (a *handler) saveSolution(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" || len(slug) > validation.MaxSlugLength {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid slug"})
		return
	}
	var in struct {
		Code     string `json:"code"`
		Language string `json:"language"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Code) == "" {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	if in.Language == "" {
		in.Language = "go"
	}
	if in.Language != "go" && in.Language != "java" && in.Language != "sql" {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "language must be go, java or sql"})
		return
	}
	saved, err := a.service.addAttempt(r.Context(), domain.Attempt{
		UserID: middleware.CurrentUser(r).ID, TaskSlug: slug, Code: in.Code, Status: "saved", Language: in.Language,
	})
	if err != nil {
		httpx.Fail(w, err, "save solution")
		return
	}
	httpx.JSON(w, http.StatusOK, saved)
}
