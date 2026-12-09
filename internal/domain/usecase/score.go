package usecase

import (
	"context"
	"log/slog"

	"praktika_backend/internal/domain"
)

type ScoreUseCase struct {
	Scores domain.ScoreRepository
	Now    func() string
}

func (u *ScoreUseCase) Submit(ctx context.Context, s domain.Score) (domain.Score, error) {
	s.CreatedAt = u.Now()

	saved, err := u.Scores.CreateScore(ctx, s)
	if err != nil {
		slog.ErrorContext(ctx, "submit score", "user", s.UserName, "error", err)
		return domain.Score{}, err
	}
	return saved, nil
}
