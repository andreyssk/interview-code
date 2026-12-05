package content

import (
	"context"
	"strings"

	"github.com/app/interview-prep/internal/core/config"
	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/validation"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	repo *repository
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{repo: &repository{pool: pool}}
}

func (s *Service) content(ctx context.Context) (domain.Content, error) {
	content, err := s.repo.Content(ctx)
	content.DefaultTimeLimitSec = config.DefaultRunSeconds
	return content, err
}

func (s *Service) createTask(ctx context.Context, t domain.Task) (string, error) {
	// Leave space for a numeric suffix when the suggested slug is taken.
	t.Slug = strings.TrimRight(t.Slug[:min(len(t.Slug), validation.MaxSlugLength-20)], "-")
	t.Number = 0
	if err := validateTask(&t); err != nil {
		return "", domain.ValidationError(err.Error())
	}
	return s.repo.CreateTask(ctx, t)
}

func (s *Service) deleteSection(ctx context.Context, slug string) error {
	return s.repo.DeleteSection(ctx, slug)
}

func (s *Service) deleteCategory(ctx context.Context, slug string) error {
	return s.repo.DeleteCategory(ctx, slug)
}

func (s *Service) deleteCompany(ctx context.Context, slug string) error {
	return s.repo.DeleteCompany(ctx, slug)
}

func (s *Service) deleteTask(ctx context.Context, slug string) error {
	return s.repo.DeleteTask(ctx, slug)
}

func (s *Service) deleteArticle(ctx context.Context, slug string) error {
	return s.repo.DeleteArticle(ctx, slug)
}

func (s *Service) saveSection(ctx context.Context, x domain.Section) error {
	return s.repo.SaveSection(ctx, x)
}

func (s *Service) saveCategory(ctx context.Context, x domain.Category) error {
	return s.repo.SaveCategory(ctx, x)
}

func (s *Service) saveCompany(ctx context.Context, x domain.Company) error {
	return s.repo.SaveCompany(ctx, x)
}

func (s *Service) saveTask(ctx context.Context, x domain.Task) error {
	if err := validateTask(&x); err != nil {
		return domain.ValidationError(err.Error())
	}
	return s.repo.SaveTask(ctx, x)
}

func (s *Service) saveArticle(ctx context.Context, x domain.Article) error {
	if err := validateArticle(&x); err != nil {
		return domain.ValidationError(err.Error())
	}
	return s.repo.SaveArticle(ctx, x)
}

func (s *Service) SQLTaskRunInfo(ctx context.Context, slug string) (setup string, limit *int, err error) {
	return s.repo.SQLTaskRunInfo(ctx, slug)
}

func (s *Service) TaskRunInfo(ctx context.Context, slug string) (info domain.TaskRunInfo, found bool, err error) {
	return s.repo.TaskRunInfo(ctx, slug)
}

func (s *Service) moveTasksToCategory(ctx context.Context, slugs []string, from, to string) error {
	return s.repo.MoveTasksToCategory(ctx, slugs, from, to)
}

func (s *Service) findOrCreateQuestionCategory(ctx context.Context, name, baseSlug string) (domain.QuestionCategory, error) {
	return s.repo.FindOrCreateQuestionCategory(ctx, name, baseSlug)
}

func (s *Service) saveQuestionCategory(ctx context.Context, c domain.QuestionCategory) error {
	return s.repo.SaveQuestionCategory(ctx, c)
}

func (s *Service) deleteQuestionCategory(ctx context.Context, slug string) error {
	return s.repo.DeleteQuestionCategory(ctx, slug)
}

func (s *Service) saveQuestionSubcategory(ctx context.Context, c domain.QuestionSubcategory) error {
	return s.repo.SaveQuestionSubcategory(ctx, c)
}

func (s *Service) deleteQuestionSubcategory(ctx context.Context, slug string) error {
	return s.repo.DeleteQuestionSubcategory(ctx, slug)
}

func (s *Service) saveQuestion(ctx context.Context, q domain.Question) (domain.Question, error) {
	if err := validateQuestion(&q); err != nil {
		return domain.Question{}, domain.ValidationError(err.Error())
	}
	return s.repo.SaveQuestion(ctx, q)
}

func (s *Service) deleteQuestion(ctx context.Context, id int64) error {
	return s.repo.DeleteQuestion(ctx, id)
}

func (s *Service) saveQuiz(ctx context.Context, q domain.Quiz) (domain.Quiz, error) {
	if err := validateQuiz(&q); err != nil {
		return domain.Quiz{}, domain.ValidationError(err.Error())
	}
	return s.repo.SaveQuiz(ctx, q)
}

func (s *Service) deleteQuiz(ctx context.Context, id int64) error {
	return s.repo.DeleteQuiz(ctx, id)
}

func (s *Service) saveSource(ctx context.Context, x domain.Source) error {
	return s.repo.SaveSource(ctx, x)
}

func (s *Service) deleteSource(ctx context.Context, slug string) error {
	return s.repo.DeleteSource(ctx, slug)
}

func (s *Service) setSourceIcon(ctx context.Context, slug, mediaType string, data []byte) error {
	return s.repo.SetSourceIcon(ctx, slug, mediaType, data)
}

func (s *Service) clearSourceIcon(ctx context.Context, slug string) error {
	return s.repo.ClearSourceIcon(ctx, slug)
}

func (s *Service) sourceIcon(ctx context.Context, slug string) (mediaType string, data []byte, err error) {
	return s.repo.SourceIcon(ctx, slug)
}

func (s *Service) findOrCreateCompany(ctx context.Context, name, baseSlug string) (domain.Company, error) {
	return s.repo.FindOrCreateCompany(ctx, name, baseSlug)
}
