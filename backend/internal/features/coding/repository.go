package coding

import (
	"context"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct{ pool *pgxpool.Pool }

func (s *repository) AddAttempt(ctx context.Context, a domain.Attempt) (domain.Attempt, error) {
	err := s.pool.QueryRow(ctx,
		`WITH attempt AS (
			INSERT INTO attempts (user_id, task_slug, code, status, output, duration_ms, solve_time_ms, language)
			VALUES ($7, $1, $2, $3, $4, $5, $6, COALESCE(NULLIF($8, ''), 'go'))
			RETURNING id, created_at, user_id, task_slug, status
		), award AS (
			INSERT INTO xp_awards (user_id, kind, item_key, topic, xp)
			SELECT a.user_id, 'task',
				CASE WHEN a.status = 'passed' THEN a.task_slug ELSE a.id::text END, 'go',
				CASE t.difficulty WHEN 'easy' THEN 50 WHEN 'medium' THEN 100 WHEN 'hard' THEN 150 END
				* CASE WHEN a.status = 'passed' THEN 1 ELSE -0.5 END
			FROM attempt a JOIN tasks t ON t.slug = a.task_slug
			WHERE a.status IN ('passed', 'failed') AND (t.test_code IS NOT NULL OR t.tests <> '[]'::jsonb) AND a.user_id IS NOT NULL
			ON CONFLICT DO NOTHING
		)
		SELECT id, created_at FROM attempt`,
		a.TaskSlug, a.Code, a.Status, a.Output, a.DurationMs, a.SolveTimeMs, a.UserID, a.Language).Scan(&a.ID, &a.CreatedAt)
	return a, err
}

func (s *repository) Stats(ctx context.Context, userID int64) ([]domain.TaskStats, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT task_slug,
		       COUNT(*) FILTER (WHERE status IN ('passed', 'manual')),
		       COUNT(*) FILTER (WHERE status IN ('failed', 'compile', 'timeout')),
		       MAX(created_at)
		FROM attempts WHERE user_id = $1 GROUP BY task_slug ORDER BY task_slug`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TaskStats{}
	for rows.Next() {
		var t domain.TaskStats
		if err := rows.Scan(&t.TaskSlug, &t.Passed, &t.Failed, &t.LastAttemptAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AddManualSolve records one self-reported solve when the task cannot be submitted in the selected language.
func (s *repository) AddManualSolve(ctx context.Context, userID int64, slug, language string) error {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO attempts (user_id, task_slug, code, status, language)
		SELECT $1, slug, '', 'manual', $3 FROM tasks
		WHERE slug = $2 AND ($3 = 'java' OR (test_code IS NULL AND tests = '[]'::jsonb))`, userID, slug, language)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return err
}

// Attempts returns the newest attempts for a task, newest first.
func (s *repository) Attempts(ctx context.Context, userID int64, slug string, limit int) ([]domain.Attempt, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT a.id, a.task_slug, a.code, a.status, a.output, a.duration_ms, a.solve_time_ms, a.language, a.created_at, m.id, m.type_id, t.title
		 FROM attempts a
		 LEFT JOIN mistakes m ON m.attempt_id = a.id
		 LEFT JOIN mistake_types t ON t.id = m.type_id
		 WHERE a.user_id = $3 AND a.task_slug = $1 ORDER BY a.created_at DESC, a.id DESC LIMIT $2`, slug, limit, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Attempt{}
	for rows.Next() {
		var a domain.Attempt
		var mID, mType *int64
		var mTitle *string
		if err := rows.Scan(&a.ID, &a.TaskSlug, &a.Code, &a.Status, &a.Output, &a.DurationMs, &a.SolveTimeMs, &a.Language, &a.CreatedAt, &mID, &mType, &mTitle); err != nil {
			return nil, err
		}
		if mID != nil && mType != nil && mTitle != nil {
			a.Mistake = &domain.MistakeRef{ID: *mID, TypeID: *mType, TypeTitle: *mTitle}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *repository) DeleteAttempt(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM attempts WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ClearSolveTime discards the stopwatch reading of an attempt (the attempt itself stays).
func (s *repository) ClearSolveTime(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, `UPDATE attempts SET solve_time_ms = NULL WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
