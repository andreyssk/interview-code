package content

import (
	"net/http"
)

type handler struct {
	service *Service
}

func RegisterRoutes(mux *http.ServeMux, service *Service) {
	a := &handler{service: service}
	mux.HandleFunc("GET /api/content", a.content)
	mux.HandleFunc("GET /api/sources/{slug}/icon", a.sourceIcon)
	a.registerAdminContent(mux)
}
