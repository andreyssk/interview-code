package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

type QuestionCategory struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// QuestionSubcategory is the second (and last) level under a question category.
type QuestionSubcategory struct {
	Slug     string `json:"slug"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type QuestionEncounter struct {
	Source  string  `json:"source"`
	Company *string `json:"company"`
}

type Question struct {
	ID         int64               `json:"id"`
	Title      string              `json:"title"`
	Category   *string             `json:"category"`    // optional
	Subcat     *string             `json:"subcategory"` // optional, only together with a category
	Companies  []string            `json:"companies"`   // derived from encounters
	Encounters []QuestionEncounter `json:"encounters"`
	FollowUps  []string            `json:"followUps"`
	Answer     json.RawMessage     `json:"answer"` // rich blocks
	UpdatedAt  time.Time           `json:"updatedAt"`
}

func (q *Question) deriveCompanies() {
	q.Companies = []string{}
	for _, encounter := range q.Encounters {
		if encounter.Company != nil {
			q.Companies = append(q.Companies, *encounter.Company)
		}
	}
	slices.Sort(q.Companies)
	q.Companies = slices.Compact(q.Companies)
}

func (s *Store) QuestionCategories(ctx context.Context) ([]QuestionCategory, error) {
	rows, err := s.pool.Query(ctx, `SELECT slug, name, position FROM question_categories ORDER BY position, slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuestionCategory{}
	for rows.Next() {
		var c QuestionCategory
		if err := rows.Scan(&c.Slug, &c.Name, &c.Position); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) QuestionSubcategories(ctx context.Context) ([]QuestionSubcategory, error) {
	rows, err := s.pool.Query(ctx, `SELECT slug, category_slug, name, position FROM question_subcategories ORDER BY position, slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuestionSubcategory{}
	for rows.Next() {
		var c QuestionSubcategory
		if err := rows.Scan(&c.Slug, &c.Category, &c.Name, &c.Position); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Questions(ctx context.Context) ([]Question, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT q.id, q.title, q.category_slug, q.subcategory_slug, q.answer, q.updated_at, q.follow_ups,
		       (SELECT jsonb_agg(jsonb_build_object('source', source, 'company', company_slug) ORDER BY position)
		        FROM question_encounters WHERE question_id = q.id)
		FROM questions q ORDER BY q.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Question{}
	for rows.Next() {
		var q Question
		if err := rows.Scan(&q.ID, &q.Title, &q.Category, &q.Subcat, &q.Answer, &q.UpdatedAt, &q.FollowUps, &q.Encounters); err != nil {
			return nil, err
		}
		q.deriveCompanies()
		out = append(out, q)
	}
	return out, rows.Err()
}

// FindOrCreateQuestionCategory adds a category after the existing categories or reuses a matching name.
func (s *Store) FindOrCreateQuestionCategory(ctx context.Context, name, baseSlug string) (QuestionCategory, error) {
	for suffix := 1; ; suffix++ {
		var category QuestionCategory
		err := s.pool.QueryRow(ctx, `
			SELECT slug, name, position FROM question_categories
			WHERE lower(name) = lower($1) ORDER BY position, slug LIMIT 1`, name).
			Scan(&category.Slug, &category.Name, &category.Position)
		if !errors.Is(err, pgx.ErrNoRows) {
			return category, err
		}

		slug := baseSlug
		if suffix > 1 {
			slug = fmt.Sprintf("%s-%d", baseSlug, suffix)
		}
		err = s.pool.QueryRow(ctx, `
			INSERT INTO question_categories (slug, name, position)
			SELECT $1, $2, COALESCE(MAX(position) + 1, 0) FROM question_categories
			ON CONFLICT (slug) DO NOTHING RETURNING slug, name, position`, slug, name).
			Scan(&category.Slug, &category.Name, &category.Position)
		if !errors.Is(err, pgx.ErrNoRows) {
			return category, err
		}
	}
}

func (s *Store) SaveQuestionCategory(ctx context.Context, c QuestionCategory) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO question_categories (slug, name, position) VALUES ($1, $2, $3)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, position = EXCLUDED.position`, c.Slug, c.Name, c.Position)
	return refError(err)
}

func (s *Store) DeleteQuestionCategory(ctx context.Context, slug string) error {
	return s.deleteBySlug(ctx, "question_categories", slug)
}

// SaveQuestionSubcategory creates or updates a subcategory. Moving one to another category moves its questions' link too,
// so those questions are first detached (they stay in their old category, in its "Other").
func (s *Store) SaveQuestionSubcategory(ctx context.Context, c QuestionSubcategory) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE questions SET subcategory_slug = NULL
			WHERE subcategory_slug = $1 AND category_slug IS DISTINCT FROM $2`, c.Slug, c.Category); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO question_subcategories (slug, category_slug, name, position) VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET category_slug = EXCLUDED.category_slug, name = EXCLUDED.name, position = EXCLUDED.position`,
			c.Slug, c.Category, c.Name, c.Position)
		return err
	})
	return refError(err)
}

func (s *Store) DeleteQuestionSubcategory(ctx context.Context, slug string) error {
	return s.deleteBySlug(ctx, "question_subcategories", slug)
}

// SaveQuestion creates a question (ID 0) or updates it and its encounters. A nil FollowUps leaves existing follow-ups intact.
func (s *Store) SaveQuestion(ctx context.Context, q Question) (Question, error) {
	if len(q.Encounters) == 0 {
		q.Encounters = []QuestionEncounter{{}}
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if q.ID == 0 {
			if err := tx.QueryRow(ctx,
				`INSERT INTO questions (title, answer, category_slug, subcategory_slug, follow_ups)
				 VALUES ($1, $2, $3, $4, COALESCE($5::text[], '{}')) RETURNING id, updated_at, follow_ups`,
				q.Title, q.Answer, q.Category, q.Subcat, q.FollowUps).Scan(&q.ID, &q.UpdatedAt, &q.FollowUps); err != nil {
				return err
			}
		} else {
			err := tx.QueryRow(ctx,
				`UPDATE questions SET title = $2, answer = $3, category_slug = $4, subcategory_slug = $5,
				 follow_ups = COALESCE($6::text[], follow_ups), updated_at = now()
				 WHERE id = $1 RETURNING updated_at, follow_ups`,
				q.ID, q.Title, q.Answer, q.Category, q.Subcat, q.FollowUps).Scan(&q.UpdatedAt, &q.FollowUps)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM question_encounters WHERE question_id = $1`, q.ID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO question_encounters (question_id, position, source, company_slug)
			SELECT $1, position, encounter->>'source', encounter->>'company'
			FROM jsonb_array_elements($2::jsonb) WITH ORDINALITY AS encounters(encounter, position)`, q.ID, q.Encounters)
		return err
	})
	if err != nil {
		return Question{}, refError(err)
	}
	q.deriveCompanies()
	return q, nil
}

func (s *Store) DeleteQuestion(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM questions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
