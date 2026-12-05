package coding

import (
	"context"
	"errors"
	"time"

	"github.com/app/interview-prep/internal/core/config"
	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

type sqlRequest struct {
	TaskSlug string `json:"taskSlug"`
	Code     string `json:"code"`
	Prepare  bool   `json:"prepare"`
}

func (s *Service) sqlTables(ctx context.Context) ([]domain.SQLTable, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DefaultRunSeconds*time.Second)
	defer cancel()
	return s.sql.listTables(ctx)
}

func (s *Service) runSQL(ctx context.Context, userID int64, req sqlRequest) (runResponse, error) {
	setup, taskLimit, lookupErr := s.tasks.SQLTaskRunInfo(ctx, req.TaskSlug)
	if lookupErr != nil {
		return runResponse{}, lookupErr
	}
	limitSec := config.DefaultRunSeconds
	if taskLimit != nil {
		limitSec = max(1, min(*taskLimit, config.MaxRunSeconds))
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, time.Duration(limitSec)*time.Second)
	defer cancel()
	key := sqlSessionKey{userID: userID, taskSlug: req.TaskSlug}
	result, output, err := s.sql.executeSQL(ctx, key, limitSec, req.Prepare, setup, req.Code)
	resp := runResponse{
		OK: err == nil, Stage: "run", Output: output, TimeLimitSec: limitSec, SQL: result,
		DurationMs: time.Since(start).Milliseconds(),
	}
	if err != nil {
		resp.ExitCode = 1
		var pgErr *pgconn.PgError
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || (errors.As(err, &pgErr) && pgErr.Code == "57014") {
			resp.TimedOut = true
		}
		resp.Output = err.Error()
	}
	resp.Status = statusOf(resp)
	return resp, nil
}
