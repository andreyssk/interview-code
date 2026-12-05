package study

import (
	"net/http"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
)

func (a *handler) progress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.progress(r.Context(), middleware.CurrentUser(r).ID)
	if err != nil {
		httpx.Fail(w, err, "read progress")
		return
	}
	httpx.JSON(w, http.StatusOK, progress)
}

func (a *handler) completePractice(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if kind != "quiz" && kind != "skill" {
		httpx.BadRequest(w, "kind must be quiz or skill")
		return
	}
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Correct *bool `json:"correct"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Correct == nil {
		httpx.BadRequest(w, "correct is required")
		return
	}
	if err := a.service.completePractice(r.Context(), middleware.CurrentUser(r).ID, kind, id, *in.Correct); err != nil {
		httpx.Fail(w, err, "complete practice")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) getLevelSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := a.service.levelSettings(r.Context())
	if err != nil {
		httpx.Fail(w, err, "read level settings")
		return
	}
	httpx.JSON(w, http.StatusOK, settings)
}

func (a *handler) setLevelSettings(w http.ResponseWriter, r *http.Request) {
	var settings domain.LevelSettings
	if !httpx.Decode(w, r, &settings) {
		return
	}
	if err := a.service.saveLevelSettings(r.Context(), settings); err != nil {
		httpx.Fail(w, err, "save level settings")
		return
	}
	httpx.JSON(w, http.StatusOK, settings)
}
