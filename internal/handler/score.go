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
	if err := h.Validator.Var(name, "required,max=20,alpha"); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, validationMessage(err, "X-User-Name header"))
	}

	var req dto.SubmitScoreRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "body must be valid JSON with integer values")
	}
	if err := h.Validator.Struct(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, validationMessage(err, "body"))
	}

	score := req.ToDomain()
	score.UserName = name

	saved, err := h.ScoreUC.Submit(c.Request().Context(), score)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, dto.NewScoreResponse(saved))
}                                                           // POST /v1/scores
func (h *ScoreHandler) GetLeaderboard(c echo.Context) error { return nil } // GET /v1/scores
