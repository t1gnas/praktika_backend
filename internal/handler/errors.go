package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"praktika_backend/internal/domain"

	"github.com/labstack/echo/v4"
)

type errorResponse struct {
	Error string `json:"error"`
}

func HTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	status, message := statusAndMessage(err)

	if err := c.JSON(status, errorResponse{Error: message}); err != nil {
		slog.ErrorContext(c.Request().Context(), "write error response", "error", err)
	}
}

func statusAndMessage(err error) (int, string) {
	var httpErr *echo.HTTPError
	switch {
	case errors.As(err, &httpErr):
		return httpErr.Code, fmt.Sprint(httpErr.Message)
	case errors.Is(err, domain.ErrDatabase):
		return http.StatusInternalServerError, "internal server error"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
