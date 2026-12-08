package domain

import "context"

type ScoreRepository interface {
	Create(ctx context.Context, s Score) (Score, error)
	Leaderboard(ctx context.Context, limit int) ([]Score, error)
}
