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

func (u *ScoreUseCase) Leaderboard(ctx context.Context, l domain.LeaderboardFilter) ([]domain.Score, error) {
	retrieved, err := u.Scores.RetrieveScores(ctx, l)
	if err != nil {
		slog.ErrorContext(ctx, "retrieve score", "user", l.User, "error", err)
		return nil, err
	}
	return retrieved, nil
}
