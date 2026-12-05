package mistakes

import (
	"net/http"
)

type handler struct {
	service *Service
}

func RegisterRoutes(mux *http.ServeMux, service *Service) {
	a := &handler{service: service}
	mux.HandleFunc("GET /api/mistake-types", a.listMistakeTypes)
	mux.HandleFunc("POST /api/mistake-types", a.createMistakeType)
	mux.HandleFunc("GET /api/mistake-types/{id}", a.getMistakeType)
	mux.HandleFunc("PATCH /api/mistake-types/{id}", a.updateMistakeType)
	mux.HandleFunc("DELETE /api/mistake-types/{id}", a.deleteMistakeType)
	mux.HandleFunc("POST /api/mistakes", a.addMistake)
	mux.HandleFunc("PATCH /api/mistakes/{id}", a.moveMistake)
	mux.HandleFunc("DELETE /api/mistakes/{id}", a.deleteMistake)
}
