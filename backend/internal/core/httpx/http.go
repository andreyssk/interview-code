package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/app/interview-prep/internal/core/domain"
)

const MaxBody = 1 << 20

func PathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

func Fail(w http.ResponseWriter, err error, what string) {
	var invalid domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		BadRequest(w, invalid.Error())
	case errors.Is(err, domain.ErrNotFound):
		JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	default:
		log.Printf("%s: %v", what, err)
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return false
	}
	return true
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func BadRequest(w http.ResponseWriter, msg string) {
	JSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}
