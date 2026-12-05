package mistakes

import (
	"errors"
	"net/http"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
)

func (a *handler) listMistakeTypes(w http.ResponseWriter, r *http.Request) {
	types, err := a.service.listMistakeTypes(r.Context(), middleware.CurrentUser(r).ID)
	if err != nil {
		mistakeFail(w, err, "list mistake types")
		return
	}
	httpx.JSON(w, http.StatusOK, types)
}

type typeInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func readTypeInput(w http.ResponseWriter, r *http.Request) (typeInput, bool) {
	var in typeInput
	if !httpx.Decode(w, r, &in) {
		return in, false
	}
	return in, true
}

func (a *handler) createMistakeType(w http.ResponseWriter, r *http.Request) {
	in, ok := readTypeInput(w, r)
	if !ok {
		return
	}
	t, err := a.service.createMistakeType(r.Context(), middleware.CurrentUser(r).ID, in.Title, in.Description)
	if err != nil {
		mistakeFail(w, err, "create mistake type")
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (a *handler) updateMistakeType(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	in, ok := readTypeInput(w, r)
	if !ok {
		return
	}
	t, err := a.service.updateMistakeType(r.Context(), middleware.CurrentUser(r).ID, id, in.Title, in.Description)
	if err != nil {
		mistakeFail(w, err, "update mistake type")
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

func (a *handler) getMistakeType(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	d, err := a.service.getMistakeType(r.Context(), middleware.CurrentUser(r).ID, id)
	if err != nil {
		mistakeFail(w, err, "get mistake type")
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (a *handler) deleteMistakeType(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.service.deleteMistakeType(r.Context(), middleware.CurrentUser(r).ID, id); err != nil {
		mistakeFail(w, err, "delete mistake type")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) addMistake(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AttemptID int64 `json:"attemptId"`
		TypeID    int64 `json:"typeId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.AttemptID <= 0 || in.TypeID <= 0 {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "attemptId and typeId are required"})
		return
	}
	m, err := a.service.addMistake(r.Context(), middleware.CurrentUser(r).ID, in.AttemptID, in.TypeID)
	if err != nil {
		mistakeFail(w, err, "add mistake")
		return
	}
	httpx.JSON(w, http.StatusCreated, m)
}

func (a *handler) deleteMistake(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	if err := a.service.deleteMistake(r.Context(), middleware.CurrentUser(r).ID, id); err != nil {
		mistakeFail(w, err, "delete mistake")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) moveMistake(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		TypeID int64 `json:"typeId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.TypeID <= 0 {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "typeId is required"})
		return
	}
	m, err := a.service.moveMistake(r.Context(), middleware.CurrentUser(r).ID, id, in.TypeID)
	if err != nil {
		mistakeFail(w, err, "move mistake")
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}

func mistakeFail(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, errAttemptPassed):
		httpx.BadRequest(w, "only failed attempts can be added to mistakes")
	case errors.Is(err, domain.ErrDuplicate):
		httpx.JSON(w, http.StatusConflict, map[string]string{"error": "this attempt is already in the journal"})
	default:
		httpx.Fail(w, err, what)
	}
}
