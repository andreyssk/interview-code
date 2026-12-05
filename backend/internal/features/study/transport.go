package study

import (
	"net/http"
)

type handler struct {
	service *Service
}

func RegisterRoutes(mux *http.ServeMux, service *Service) {
	a := &handler{service: service}
	mux.HandleFunc("GET /api/sessions", a.listSessions)
	mux.HandleFunc("POST /api/sessions", a.startStudySession)
	mux.HandleFunc("GET /api/sessions/{id}", a.getSession)
	mux.HandleFunc("PUT /api/sessions/{id}/rating", a.rateSessionItem)
	mux.HandleFunc("DELETE /api/sessions/{id}", a.deleteSession)
	mux.HandleFunc("GET /api/admin/level-settings", a.getLevelSettings)
	mux.HandleFunc("PUT /api/admin/level-settings", a.setLevelSettings)
	mux.HandleFunc("GET /api/progress", a.progress)
	mux.HandleFunc("PUT /api/progress/{kind}/{id}", a.completePractice)
	a.registerRefine(mux)
}
