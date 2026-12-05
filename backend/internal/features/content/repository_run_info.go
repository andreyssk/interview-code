package content

import (
	"context"
	"errors"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

// SQLTaskRunInfo returns the setup script and time limit for a SQL task.
func (s *repository) SQLTaskRunInfo(ctx context.Context, slug string) (setup string, limit *int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT COALESCE(t.sql_setup, ''), t.time_limit_sec
		FROM tasks t
		WHERE t.slug = $1 AND (t.sql_setup IS NOT NULL
		OR EXISTS (SELECT 1 FROM task_sections ts WHERE ts.task_id = t.id AND ts.section_slug = 'sql')
		OR EXISTS (
			SELECT 1 FROM task_categories tc JOIN categories c ON c.slug = tc.category_slug
			WHERE tc.task_id = t.id AND (c.slug = 'sql' OR c.section_slug = 'sql')
		))`, slug).Scan(&setup, &limit)
	if errors.Is(err, pgx.ErrNoRows) {
		err = domain.ErrNotFound
	}
	return
}

// TaskRunInfo looks a task up by slug; found is false when there is no such task.
func (s *repository) TaskRunInfo(ctx context.Context, slug string) (info domain.TaskRunInfo, found bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT (test_code IS NOT NULL OR tests <> '[]'::jsonb), test_code, time_limit_sec FROM tasks WHERE slug = $1`, slug).Scan(&info.HasTests, &info.TestCode, &info.TimeLimitSec)
	if errors.Is(err, pgx.ErrNoRows) {
		return info, false, nil
	}
	return info, err == nil, err
}
