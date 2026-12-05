package coding

import (
	"net/http"
)

type handler struct {
	service *Service
}

func RegisterRoutes(mux *http.ServeMux, service *Service) {
	a := &handler{service: service}
	mux.HandleFunc("GET /api/recent-tasks", a.listRecentTasks)
	mux.HandleFunc("POST /api/recent-tasks", a.recordRecentTask)
	mux.HandleFunc("DELETE /api/recent-tasks", a.clearRecentTasks)
	mux.HandleFunc("POST /api/run", a.run)
	mux.HandleFunc("POST /api/run/sql", a.runSQL)
	mux.HandleFunc("GET /api/sql/tables", a.sqlTables)
	mux.HandleFunc("POST /api/tasks/{slug}/saved", a.saveSolution)
	mux.HandleFunc("POST /api/tasks/{slug}/manual-solves", a.manualSolve)
	mux.HandleFunc("GET /api/stats", a.stats)
	mux.HandleFunc("GET /api/tasks/{slug}/attempts", a.attempts)
	mux.HandleFunc("DELETE /api/attempts/{id}", a.deleteAttempt)
	mux.HandleFunc("DELETE /api/attempts/{id}/solve-time", a.clearSolveTime)
}
