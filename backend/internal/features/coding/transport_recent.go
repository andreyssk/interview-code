package coding

import (
	"net/http"

	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/core/validation"
)

func (a *handler) listRecentTasks(w http.ResponseWriter, r *http.Request) {
	slugs, err := a.service.recentTasks(r.Context(), middleware.CurrentUser(r).ID)
	if err != nil {
		httpx.Fail(w, err, "recent tasks")
		return
	}
	httpx.JSON(w, http.StatusOK, slugs)
}

// recordRecentTask notes that the user opened a task.
func (a *handler) recordRecentTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Slug string `json:"slug"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Slug == "" || len(in.Slug) > validation.MaxSlugLength {
		httpx.BadRequest(w, "invalid slug")
		return
	}
	if err := a.service.recordRecentTask(r.Context(), middleware.CurrentUser(r).ID, in.Slug); err != nil {
		httpx.Fail(w, err, "record recent task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) clearRecentTasks(w http.ResponseWriter, r *http.Request) {
	if err := a.service.clearRecentTasks(r.Context(), middleware.CurrentUser(r).ID); err != nil {
		httpx.Fail(w, err, "clear recent tasks")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
