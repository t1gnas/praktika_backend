package main

import (
	"context"
	"log"
	"os"
	"time"

	"praktika_backend/internal/domain/usecase"
	"praktika_backend/internal/handler"
	"praktika_backend/internal/repository"
	"praktika_backend/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func main() {
	ctx := context.Background()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("cannot reach database: %v", err)
	}

	if err := migrations.Up(ctx, pool); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	now := func() string {
		return time.Now().UTC().Format(time.RFC3339)
	}

	scores := repository.NewScoreRepository(pool)
	scoreHandler := &handler.ScoreHandler{
		Validator: handler.NewValidator(),
		ScoreUC:   &usecase.ScoreUseCase{Scores: scores, Now: now},
	}

	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = handler.HTTPErrorHandler

	e.POST("/v1/scores", scoreHandler.SubmitScore)
	e.GET("/v1/scores", scoreHandler.GetLeaderboard)

	log.Fatal(e.Start(":" + port))
}
