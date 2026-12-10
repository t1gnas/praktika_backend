package handler

import (
	"net/http"
	"praktika_backend/internal/domain/usecase"
	"praktika_backend/internal/handler/dto"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ScoreHandler struct {
	Validator *validator.Validate
	ScoreUC   *usecase.ScoreUseCase
}

func (h *ScoreHandler) SubmitScore(c echo.Context) error {
	name := strings.TrimSpace(c.Request().Header.Get("X-User-Name"))

	err := h.Validator.Var(name, "required,max=20,alpha")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, validationMessage(err, "X-User-Name header"))
	}

	var req dto.SubmitScoreRequest
	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "body must be valid JSON with integer values")
	}

	err = h.Validator.Struct(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, validationMessage(err, "body"))
	}

	score := req.ToDomain()
	score.UserName = name
	saved, err := h.ScoreUC.Submit(c.Request().Context(), score)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, dto.NewScoreResponse(saved))
} // POST /v1/scores
func (h *ScoreHandler) GetLeaderboard(c echo.Context) error {
	var req dto.LeaderboardFilter
	err := c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "top must be an integer")
	}

	req.User = strings.TrimSpace(req.User)
	err = h.Validator.Struct(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, validationMessage(err, "query"))
	}
	filter := req.ToDomain()

	scores, err := h.ScoreUC.Leaderboard(c.Request().Context(), filter)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.NewLeaderboardResponse(scores))
} // GET /v1/scores
