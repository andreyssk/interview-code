package study

import (
	"errors"
	"net/http"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/core/validation"
)

const maxSessionCount = 1000

// startStudySession picks the items on the server (SRS needs the user's history) and returns the stored session.
func (a *handler) startStudySession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind       string   `json:"kind"`
		Mode       string   `json:"mode"`
		Count      int      `json:"count"`
		Categories []string `json:"categories"`
		Companies  []string `json:"companies"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Kind != "question" && in.Kind != "quiz" {
		httpx.BadRequest(w, "kind must be question or quiz")
		return
	}
	if in.Mode != "random" && in.Mode != "srs" {
		httpx.BadRequest(w, "mode must be random or srs")
		return
	}
	if in.Count < 1 || in.Count > maxSessionCount {
		httpx.BadRequest(w, "count must be between 1 and 1000")
		return
	}
	if in.Kind == "quiz" {
		in.Categories = nil
		in.Companies = nil
	}
	for _, c := range in.Categories {
		if c != domain.UncategorizedSlug {
			if err := validation.Slug("category", c); err != nil {
				httpx.BadRequest(w, err.Error())
				return
			}
		}
	}
	for _, c := range in.Companies {
		if err := validation.Slug("company", c); err != nil {
			httpx.BadRequest(w, err.Error())
			return
		}
	}
	id, err := a.service.startStudySession(r.Context(), middleware.CurrentUser(r).ID, domain.SessionParams{Kind: in.Kind, Mode: in.Mode, Count: in.Count, Categories: in.Categories, Companies: in.Companies})
	if errors.Is(err, domain.ErrEmptyPool) {
		msg := "There are no questions to play in the selected categories and companies."
		if in.Kind == "quiz" {
			msg = "There are no quizzes to play."
		}
		httpx.BadRequest(w, msg)
		return
	}
	if err != nil {
		httpx.Fail(w, err, "start session")
		return
	}
	a.writeSession(w, r, id)
}

func (a *handler) writeSession(w http.ResponseWriter, r *http.Request, id int64) {
	s, err := a.service.getSession(r.Context(), middleware.CurrentUser(r).ID, id)
	if err != nil {
		httpx.Fail(w, err, "get session")
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (a *handler) listSessions(w http.ResponseWriter, r *http.Request) {
	list, err := a.service.sessions(r.Context(), middleware.CurrentUser(r).ID)
	if err != nil {
		httpx.Fail(w, err, "list sessions")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (a *handler) getSession(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	a.writeSession(w, r, id)
}

// rateSessionItem stores the user's self-assessment of one item (0 very bad … 3 correct).
func (a *handler) rateSessionItem(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Position int `json:"position"`
		Rating   int `json:"rating"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Rating < domain.RatingVeryBad || in.Rating > domain.RatingCorrect || in.Position < 0 {
		httpx.BadRequest(w, "invalid rating")
		return
	}
	if err := a.service.rateSessionItem(r.Context(), middleware.CurrentUser(r).ID, id, in.Position, in.Rating); err != nil {
		httpx.Fail(w, err, "rate session item")
		return
	}
	a.writeSession(w, r, id)
}

func (a *handler) deleteSession(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.service.deleteStudySession(r.Context(), middleware.CurrentUser(r).ID, id); err != nil {
		httpx.Fail(w, err, "delete session")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
