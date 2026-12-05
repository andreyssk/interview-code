package mistakes

import (
	"context"
	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"unicode/utf8"
)

type Service struct {
	repo *repository
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{repo: &repository{pool: pool}}
}

const (
	maxTitleRunes       = 100
	maxDescriptionRunes = 2000
)

func normalizeType(title, description string) (string, string, error) {
	title, description = strings.TrimSpace(title), strings.TrimSpace(description)
	if title == "" || utf8.RuneCountInString(title) > maxTitleRunes {
		return "", "", domain.ValidationError("title is required (max 100 characters)")
	}
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return "", "", domain.ValidationError("description is too long (max 2000 characters)")
	}
	return title, description, nil
}

func (s *Service) listMistakeTypes(ctx context.Context, userID int64) ([]domain.MistakeType, error) {
	return s.repo.ListMistakeTypes(ctx, userID)
}

func (s *Service) createMistakeType(ctx context.Context, userID int64, title, description string) (domain.MistakeType, error) {
	title, description, err := normalizeType(title, description)
	if err != nil {
		return domain.MistakeType{}, err
	}
	return s.repo.CreateMistakeType(ctx, userID, title, description)
}

func (s *Service) deleteMistakeType(ctx context.Context, userID, id int64) error {
	return s.repo.DeleteMistakeType(ctx, userID, id)
}

func (s *Service) getMistakeType(ctx context.Context, userID, id int64) (domain.MistakeTypeDetail, error) {
	return s.repo.GetMistakeType(ctx, userID, id)
}

func (s *Service) addMistake(ctx context.Context, userID, attemptID, typeID int64) (domain.Mistake, error) {
	return s.repo.AddMistake(ctx, userID, attemptID, typeID)
}

func (s *Service) deleteMistake(ctx context.Context, userID, id int64) error {
	return s.repo.DeleteMistake(ctx, userID, id)
}

func (s *Service) updateMistakeType(ctx context.Context, userID, id int64, title, description string) (domain.MistakeType, error) {
	title, description, err := normalizeType(title, description)
	if err != nil {
		return domain.MistakeType{}, err
	}
	return s.repo.UpdateMistakeType(ctx, userID, id, title, description)
}

func (s *Service) moveMistake(ctx context.Context, userID, id, typeID int64) (domain.Mistake, error) {
	return s.repo.MoveMistake(ctx, userID, id, typeID)
}
