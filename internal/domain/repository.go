package domain

import "context"

type ScoreRepository interface {
	CreateScore(ctx context.Context, s Score) (Score, error)
	Leaderboard(ctx context.Context, limit int) ([]Score, error)
}
