package study

import (
	"context"
	"errors"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *repository) RefineSkills(ctx context.Context) ([]domain.RefineSkill, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.name, count(q.id)
		FROM refine_skills s LEFT JOIN refine_questions q ON q.skill_id = s.id
		GROUP BY s.id ORDER BY lower(s.name), s.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.RefineSkill])
}

func (s *repository) RefineQuestions(ctx context.Context, skillID int64) ([]domain.RefineQuestion, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, prompt, language, answer, starter_code FROM refine_questions
		WHERE skill_id = $1 ORDER BY id`, skillID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.RefineQuestion])
}

func (s *repository) CreateRefineSkill(ctx context.Context, skill *domain.RefineSkill) error {
	err := s.pool.QueryRow(ctx, `INSERT INTO refine_skills (name) VALUES ($1) RETURNING id`,
		skill.Name).Scan(&skill.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrDuplicate
	}
	return err
}

func (s *repository) CreateRefineQuestion(ctx context.Context, skillID int64, question *domain.RefineQuestion) error {
	err := s.pool.QueryRow(ctx, `
		INSERT INTO refine_questions (skill_id, prompt, language, answer, starter_code)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		skillID, question.Prompt, question.Language, question.Answer, question.StarterCode).Scan(&question.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrNotFound
	}
	return err
}
