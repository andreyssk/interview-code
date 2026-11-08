package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Progress struct {
	TopicXP map[string]float64 `json:"topicXp"`
	Levels  map[string]int     `json:"levels"`
	Streak  int                `json:"streak"`
}

func (s *Store) Progress(ctx context.Context, userID int64) (Progress, error) {
	progress := Progress{TopicXP: map[string]float64{"go": 0, "sql": 0, "java": 0, "other": 0}}
	settings, err := s.LevelSettings(ctx)
	if err != nil {
		return progress, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT topic, (earned_at AT TIME ZONE 'UTC')::date AS day, sum(xp)::double precision, bool_or(correct)
		FROM xp_awards WHERE user_id = $1 GROUP BY topic, day ORDER BY day DESC`, userID)
	if err != nil {
		return progress, err
	}
	defer rows.Close()

	expected := time.Now().UTC().Truncate(24 * time.Hour)
	var previous time.Time
	for rows.Next() {
		var topic string
		var day time.Time
		var xp float64
		var earned bool
		if err := rows.Scan(&topic, &day, &xp, &earned); err != nil {
			return progress, err
		}
		progress.TopicXP[topic] += xp
		if !earned || day.Equal(previous) {
			continue
		}
		if previous.IsZero() && day.Equal(expected.AddDate(0, 0, -1)) {
			expected = day
		}
		if day.Equal(expected) {
			progress.Streak++
			expected = expected.AddDate(0, 0, -1)
		}
		previous = day
	}
	progress.Levels = make(map[string]int, len(progress.TopicXP))
	for topic, xp := range progress.TopicXP {
		progress.Levels[topic] = settings.level(xp)
	}
	return progress, rows.Err()
}

// CompletePractice records each outcome for a quiz or skill question once per user.
func (s *Store) CompletePractice(ctx context.Context, userID int64, kind string, id int64, correct bool) error {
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
		return ErrNotFound
	}
	return err
}
