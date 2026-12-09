package repository

import (
	"context"
	"fmt"
	"praktika_backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScoreRepository struct {
	pool *pgxpool.Pool
}

func NewScoreRepository(pool *pgxpool.Pool) *ScoreRepository {
	return &ScoreRepository{pool: pool}
}

func (r *ScoreRepository) CreateScore(ctx context.Context, s domain.Score) (domain.Score, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO scores (user_name, average, best, worst, mistakes, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, user_name, average, best, worst, mistakes, created_at`,
		s.UserName, s.Average, s.Best, s.Worst, s.Mistakes, s.CreatedAt)
	if err != nil {
		return domain.Score{}, fmt.Errorf("%w: create score: %w", domain.ErrDatabase, err)
	}
	saved, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Score])
	if err != nil {
		return domain.Score{}, fmt.Errorf("%w: create score :%w", domain.ErrDatabase, err)
	}
	return saved, nil
}

func (r *ScoreRepository) RetrieveScores(ctx context.Context, filter domain.LeaderboardFilter) ([]domain.Score, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_name, average, best, worst, mistakes, created_at
	FROM scores
	WHERE user_name ILIKE $1
	ORDER BY average ASC, id ASC
	LIMIT $2`,
		"%"+filter.User+"%", filter.Top)
	if err != nil {
		return nil, fmt.Errorf("%w: leaderboard: %w", domain.ErrDatabase, err)
	}
	scores, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Score])
	if err != nil {
		return nil, fmt.Errorf("%w: leaderboard: %w", domain.ErrDatabase, err)
	}
	return scores, nil
}
