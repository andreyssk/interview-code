package api

import (
	"net/http"

	"github.com/app/interview-prep/internal/store"
)

func (a *API) progress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.store.Progress(r.Context(), currentUser(r).ID)
	if err != nil {
		fail(w, err, "read progress")
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) completePractice(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if kind != "quiz" && kind != "skill" {
		badRequest(w, "kind must be quiz or skill")
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Correct *bool `json:"correct"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Correct == nil {
		badRequest(w, "correct is required")
		return
	}
	if err := a.store.CompletePractice(r.Context(), currentUser(r).ID, kind, id, *in.Correct); err != nil {
		fail(w, err, "complete practice")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getLevelSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := a.store.LevelSettings(r.Context())
	if err != nil {
		fail(w, err, "read level settings")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (a *API) setLevelSettings(w http.ResponseWriter, r *http.Request) {
	var settings store.LevelSettings
	if !decode(w, r, &settings) {
		return
	}
	if !settings.Valid() {
		badRequest(w, "enter six strictly increasing XP costs between 1 and 1,000,000 and a growth rate between 1 and 100 percent")
		return
	}
	if err := a.store.SaveLevelSettings(r.Context(), settings); err != nil {
		fail(w, err, "save level settings")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}
