package domain

import "context"

type ScoreRepository interface {
	CreateScore(ctx context.Context, s Score) (Score, error)
	RetrieveScores(ctx context.Context, filter LeaderboardFilter) ([]Score, error)
}
