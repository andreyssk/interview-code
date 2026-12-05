package content

import (
	"log"
	"net/http"

	"github.com/app/interview-prep/internal/core/httpx"
)

// content serves sections, categories, companies, tasks and articles in one response.
func (a *handler) content(w http.ResponseWriter, r *http.Request) {
	c, err := a.service.content(r.Context())
	if err != nil {
		log.Printf("content: %v", err)
		httpx.JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}
