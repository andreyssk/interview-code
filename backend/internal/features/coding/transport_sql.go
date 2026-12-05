package coding

import (
	"errors"
	"net/http"
	"strings"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/core/validation"
)

func (a *handler) sqlTables(w http.ResponseWriter, r *http.Request) {
	tables, err := a.service.sqlTables(r.Context())
	if err != nil {
		httpx.Fail(w, err, "list practice database tables")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, tables)
}

func (a *handler) runSQL(w http.ResponseWriter, r *http.Request) {
	var req sqlRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	if req.TaskSlug == "" || len(req.TaskSlug) > validation.MaxSlugLength || (!req.Prepare && (strings.TrimSpace(req.Code) == "" || strings.ContainsRune(req.Code, 0))) {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "a task slug and SQL statement are required"})
		return
	}
	resp, err := a.service.runSQL(r.Context(), middleware.CurrentUser(r).ID, req)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "SQL task not found"})
		return
	}
	if err != nil {
		httpx.Fail(w, err, "SQL task run info")
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}
