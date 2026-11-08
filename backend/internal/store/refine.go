package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type RefineSkill struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	QuestionCount int    `json:"questionCount"`
}

type RefineQuestion struct {
	ID          int64  `json:"id"`
	Prompt      string `json:"prompt"`
	Language    string `json:"language"`
	Answer      string `json:"answer"`
	StarterCode string `json:"starterCode"`
}

func (s *Store) RefineSkills(ctx context.Context) ([]RefineSkill, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.name, count(q.id)
		FROM refine_skills s LEFT JOIN refine_questions q ON q.skill_id = s.id
		GROUP BY s.id ORDER BY lower(s.name), s.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RefineSkill])
}

func (s *Store) RefineQuestions(ctx context.Context, skillID int64) ([]RefineQuestion, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, prompt, language, answer, starter_code FROM refine_questions
		WHERE skill_id = $1 ORDER BY id`, skillID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RefineQuestion])
}

func (s *Store) CreateRefineSkill(ctx context.Context, skill *RefineSkill) error {
	return s.pool.QueryRow(ctx, `INSERT INTO refine_skills (name) VALUES ($1) RETURNING id`,
		skill.Name).Scan(&skill.ID)
}

func (s *Store) CreateRefineQuestion(ctx context.Context, skillID int64, question *RefineQuestion) error {
	return s.pool.QueryRow(ctx, `
		INSERT INTO refine_questions (skill_id, prompt, language, answer, starter_code)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		skillID, question.Prompt, question.Language, question.Answer, question.StarterCode).Scan(&question.ID)
}
