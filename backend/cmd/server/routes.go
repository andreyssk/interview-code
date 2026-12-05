package main

import (
	"context"
	"net/http"

	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
	"github.com/app/interview-prep/internal/features/auth"
	"github.com/app/interview-prep/internal/features/coding"
	"github.com/app/interview-prep/internal/features/content"
	"github.com/app/interview-prep/internal/features/mistakes"
	"github.com/app/interview-prep/internal/features/study"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type application struct {
	auth    *auth.Service
	handler http.Handler
}

func newApplication(pool *pgxpool.Pool, sqlRunner *pgconn.Config) *application {
	accounts := auth.New(pool)
	catalog := content.New(pool)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	auth.RegisterRoutes(mux, accounts)
	content.RegisterRoutes(mux, catalog)
	coding.RegisterRoutes(mux, coding.New(pool, catalog, sqlRunner))
	study.RegisterRoutes(mux, study.New(pool))
	mistakes.RegisterRoutes(mux, mistakes.New(pool))
	return &application{auth: accounts, handler: middleware.Protect(accounts.SessionUser, mux)}
}

func (s *application) bootstrap(ctx context.Context, username, password string) error {
	return s.auth.Bootstrap(ctx, username, password)
}
