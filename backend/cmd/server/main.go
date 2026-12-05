package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/app/interview-prep/internal/core/config"
	"github.com/app/interview-prep/internal/core/db"
	"github.com/app/interview-prep/migrations"
	"github.com/jackc/pgx/v5/pgconn"
)

func main() {
	// .env next to the Makefile (when started from the repo root) or in backend/.
	config.Load("../.env")
	config.Load(".env")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, config.Env("DATABASE_URL", "postgres://prep:prep@localhost:5432/prep?sslmode=disable"))
	if err != nil {
		log.Fatalf("connect db (is it running? try `make db`): %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Localhost only: this server executes arbitrary Go code.
	addr := config.Env("ADDR", "127.0.0.1:8080")
	sqlRunner, err := pgconn.ParseConfig(config.Env("SQL_RUNNER_DATABASE_URL", "postgres://sql_runner:practice@127.0.0.1:5433/sql_practice?sslmode=disable"))
	if err != nil {
		log.Fatal("invalid SQL_RUNNER_DATABASE_URL")
	}
	server := newApplication(pool, sqlRunner)
	if err := server.bootstrap(ctx, os.Getenv("ADMIN_USERNAME"), os.Getenv("ADMIN_PASSWORD")); err != nil {
		log.Fatalf("bootstrap admin: %v", err)
	}
	srv := &http.Server{Addr: addr, Handler: server.handler, ReadHeaderTimeout: 10 * time.Second}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
