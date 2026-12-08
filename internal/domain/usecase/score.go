package usecase

import (
	"context"
	"log/slog"
	"time"

	"praktika_backend/internal/domain"
)

type ScoreUseCase struct {
	repo domain.ScoreRepository
	Now  func() time.Time
}

func NewScoreUseCase(repo domain.ScoreRepository) *ScoreUseCase {
	return &ScoreUseCase{
		repo: repo,
		Now:  time.Now,
	}
}

func (u *ScoreUseCase) Submit(ctx context.Context, s domain.Score) (domain.Score, error) {
	s.CreatedAt = u.Now().UTC().Format(time.RFC3339)

	saved, err := u.repo.CreateScore(ctx, s)
	if err != nil {
		slog.ErrorContext(ctx, "submit score", "user", s.UserName, "error", err)
		return domain.Score{}, err
	}
	return saved, nil
}
