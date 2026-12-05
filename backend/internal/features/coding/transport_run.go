package coding

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/core/validation"
)

func (a *handler) run(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, httpx.MaxBody)
	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Code == "" {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	if len(req.TaskSlug) > validation.MaxSlugLength {
		httpx.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid taskSlug"})
		return
	}

	resp, err := a.service.run(r.Context(), middleware.CurrentUser(r), req)
	var setup runSetupError
	switch {
	case errors.Is(err, errMissingTests):
		httpx.JSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, errSaveAttempt), errors.As(err, &setup):
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	case err != nil:
		httpx.Fail(w, err, "run")
	default:
		httpx.JSON(w, http.StatusOK, resp)
	}
}
