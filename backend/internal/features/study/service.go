package study

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	repo *repository
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{repo: &repository{pool: pool}}
}

func (s *Service) startStudySession(ctx context.Context, userID int64, params domain.SessionParams) (int64, error) {
	candidates, err := s.repo.candidates(ctx, userID, params)
	if err != nil {
		return 0, err
	}
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	picked := pickCandidates(candidates, params.Count, params.Mode == "srs", time.Now(), rng)
	if len(picked) == 0 {
		return 0, domain.ErrEmptyPool
	}
	return s.repo.createSession(ctx, userID, params, picked)
}

func (s *Service) sessions(ctx context.Context, userID int64) ([]domain.Session, error) {
	return s.repo.Sessions(ctx, userID)
}

func (s *Service) getSession(ctx context.Context, userID, id int64) (domain.Session, error) {
	return s.repo.GetSession(ctx, userID, id)
}

func (s *Service) rateSessionItem(ctx context.Context, userID, id int64, position, rating int) error {
	return s.repo.RateSessionItem(ctx, userID, id, position, rating)
}

func (s *Service) deleteStudySession(ctx context.Context, userID, id int64) error {
	return s.repo.DeleteStudySession(ctx, userID, id)
}

func (s *Service) levelSettings(ctx context.Context) (domain.LevelSettings, error) {
	return s.repo.LevelSettings(ctx)
}

func (s *Service) saveLevelSettings(ctx context.Context, settings domain.LevelSettings) error {
	if !settings.Valid() {
		return domain.ValidationError("enter six strictly increasing XP costs between 1 and 1,000,000 and a growth rate between 1 and 100 percent")
	}
	return s.repo.SaveLevelSettings(ctx, settings)
}

func (s *Service) progress(ctx context.Context, userID int64) (domain.Progress, error) {
	progress := domain.Progress{TopicXP: map[string]float64{"go": 0, "sql": 0, "java": 0, "other": 0}}
	settings, err := s.repo.LevelSettings(ctx)
	if err != nil {
		return progress, err
	}
	awards, err := s.repo.dailyAwards(ctx, userID)
	if err != nil {
		return progress, err
	}

	expected := time.Now().UTC().Truncate(24 * time.Hour)
	var previous time.Time
	for _, award := range awards {
		progress.TopicXP[award.topic] += award.xp
		if !award.earned || award.day.Equal(previous) {
			continue
		}
		if previous.IsZero() && award.day.Equal(expected.AddDate(0, 0, -1)) {
			expected = award.day
		}
		if award.day.Equal(expected) {
			progress.Streak++
			expected = expected.AddDate(0, 0, -1)
		}
		previous = award.day
	}
	progress.Levels = make(map[string]int, len(progress.TopicXP))
	for topic, xp := range progress.TopicXP {
		progress.Levels[topic] = settings.Level(xp)
	}
	return progress, nil
}

func (s *Service) completePractice(ctx context.Context, userID int64, kind string, id int64, correct bool) error {
	return s.repo.CompletePractice(ctx, userID, kind, id, correct)
}

func (s *Service) refineSkills(ctx context.Context) ([]domain.RefineSkill, error) {
	return s.repo.RefineSkills(ctx)
}

func (s *Service) refineQuestions(ctx context.Context, skillID int64) ([]domain.RefineQuestion, error) {
	return s.repo.RefineQuestions(ctx, skillID)
}

func (s *Service) createRefineSkill(ctx context.Context, skill *domain.RefineSkill) error {
	return s.repo.CreateRefineSkill(ctx, skill)
}

func (s *Service) createRefineQuestion(ctx context.Context, skillID int64, question *domain.RefineQuestion) error {
	return s.repo.CreateRefineQuestion(ctx, skillID, question)
}
