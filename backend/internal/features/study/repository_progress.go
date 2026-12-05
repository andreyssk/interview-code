package study

import (
	"context"
	"time"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

type dailyAward struct {
	topic  string
	day    time.Time
	xp     float64
	earned bool
}

func (s *repository) dailyAwards(ctx context.Context, userID int64) ([]dailyAward, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT topic, (earned_at AT TIME ZONE 'UTC')::date AS day, sum(xp)::double precision, bool_or(correct)
		FROM xp_awards WHERE user_id = $1 GROUP BY topic, day ORDER BY day DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dailyAward, error) {
		var award dailyAward
		err := row.Scan(&award.topic, &award.day, &award.xp, &award.earned)
		return award, err
	})
}

// CompletePractice records each outcome for a quiz or skill question once per user.
func (s *repository) CompletePractice(ctx context.Context, userID int64, kind string, id int64, correct bool) error {
	return completePractice(ctx, s.pool, userID, kind, id, correct)
}

type progressQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func completePractice(ctx context.Context, db progressQuerier, userID int64, kind string, id int64, correct bool) error {
	var exists bool
	err := db.QueryRow(ctx, `
		WITH item AS (
			SELECT language, 10 AS xp FROM quizzes
			WHERE $2 = 'quiz' AND id = $3
			  AND EXISTS (SELECT 1 FROM quiz_stages WHERE quiz_id = $3)
			UNION ALL
			SELECT language, 5 FROM refine_questions WHERE $2 = 'skill' AND id = $3
		), award AS (
			INSERT INTO xp_awards (user_id, kind, item_key, topic, xp)
			SELECT $1, $2, $3::bigint::text,
				CASE lower(language) WHEN 'go' THEN 'go' WHEN 'sql' THEN 'sql' WHEN 'java' THEN 'java' ELSE 'other' END,
				CASE WHEN $4 THEN xp ELSE -xp / 2.0 END
			FROM item ON CONFLICT DO NOTHING
		)
		SELECT EXISTS (SELECT 1 FROM item)`, userID, kind, id, correct).Scan(&exists)
	if err == nil && !exists {
		return domain.ErrNotFound
	}
	return err
}
