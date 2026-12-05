package content

import (
	"context"
	"errors"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

func (s *repository) Quizzes(ctx context.Context) ([]domain.Quiz, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT q.id, q.title, q.language, q.updated_at,
		       COALESCE((SELECT array_agg(company_slug ORDER BY company_slug) FROM quiz_companies WHERE quiz_id = q.id), '{}'),
		       COALESCE((SELECT array_agg(source_slug ORDER BY source_slug) FROM quiz_sources WHERE quiz_id = q.id), '{}')
		FROM quizzes q ORDER BY q.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Quiz{}
	byID := map[int64]int{}
	for rows.Next() {
		var q domain.Quiz
		if err := rows.Scan(&q.ID, &q.Title, &q.Language, &q.UpdatedAt, &q.Companies, &q.Sources); err != nil {
			return nil, err
		}
		q.Stages = []domain.QuizStage{}
		byID[q.ID] = len(out)
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	srows, err := s.pool.Query(ctx, `SELECT quiz_id, code, answer, explanation, follow_ups FROM quiz_stages ORDER BY quiz_id, position`)
	if err != nil {
		return nil, err
	}
	defer srows.Close()
	for srows.Next() {
		var id int64
		var st domain.QuizStage
		if err := srows.Scan(&id, &st.Code, &st.Answer, &st.Explanation, &st.FollowUps); err != nil {
			return nil, err
		}
		if i, ok := byID[id]; ok {
			out[i].Stages = append(out[i].Stages, st)
		}
	}
	return out, srows.Err()
}

// SaveQuiz creates a quiz (ID 0) or replaces an existing one and returns the saved quiz.
func (s *repository) SaveQuiz(ctx context.Context, q domain.Quiz) (domain.Quiz, error) {
	id := q.ID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if id == 0 {
			if err := tx.QueryRow(ctx,
				`INSERT INTO quizzes (title, language) VALUES ($1, $2) RETURNING id, updated_at`,
				q.Title, q.Language).Scan(&id, &q.UpdatedAt); err != nil {
				return err
			}
		} else {
			err := tx.QueryRow(ctx,
				`UPDATE quizzes SET title = $2, language = $3, updated_at = now() WHERE id = $1 RETURNING updated_at`,
				id, q.Title, q.Language).Scan(&q.UpdatedAt)
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			if err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM quiz_stages WHERE quiz_id = $1`, id); err != nil {
			return err
		}
		for i, st := range q.Stages {
			if _, err := tx.Exec(ctx,
				`INSERT INTO quiz_stages (quiz_id, position, code, answer, explanation, follow_ups)
				 VALUES ($1, $2, $3, $4, $5, COALESCE($6::jsonb, '[]'))`,
				id, i, st.Code, st.Answer, st.Explanation, st.FollowUps); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM quiz_companies WHERE quiz_id = $1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO quiz_companies (quiz_id, company_slug) SELECT $1, unnest($2::text[])`, id, q.Companies); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM quiz_sources WHERE quiz_id = $1`, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO quiz_sources (quiz_id, source_slug) SELECT $1, unnest($2::text[])`, id, q.Sources)
		return err
	})
	if err != nil {
		return domain.Quiz{}, refError(err)
	}
	q.ID = id
	return q, nil
}

func (s *repository) DeleteQuiz(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM quizzes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
