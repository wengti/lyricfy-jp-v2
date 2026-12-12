// Package quiz holds the HTTP handlers for /api/quiz: they read the request, call the quiz
// service and write responses. URLs are mapped in the route package.
package quiz

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"

	quizservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/quiz"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

type Handler struct {
	svc *quizservice.Service
}

func NewHandler(svc *quizservice.Service) *Handler {
	return &Handler{svc: svc}
}

// Words handles GET /api/quiz/words: it responds with the dictionary words to quiz, as a list
// of entries. Both query parameters are optional:
//
//	mode   newest (default): the most recently added words, newest first
//	       random: words picked at random, in random order
//	count  how many words, 1 to 100 (default 20). A smaller dictionary comes back whole.
func (h *Handler) Words(c *echo.Context) error {
	mode := quizservice.Mode(strings.TrimSpace(c.QueryParam("mode")))
	if mode == "" {
		mode = quizservice.ModeNewest
	}
	count := quizservice.DefaultCount
	if raw := c.QueryParam("count"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "count must be a whole number")
		}
		count = n
	}

	words, err := h.svc.SelectWords(c.Request().Context(), mode, count)
	switch {
	case errors.Is(err, quizservice.ErrInvalidMode), errors.Is(err, quizservice.ErrInvalidCount):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case err != nil:
		return err
	}
	return response.OK(c, words)
}
