// Package grammar holds the HTTP handlers for /api/grammar: they read the request, call the
// grammar service and write responses. URLs are mapped in the route package.
package grammar

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"

	grammarservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/grammar"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

type Handler struct {
	svc *grammarservice.Service
}

func NewHandler(svc *grammarservice.Service) *Handler {
	return &Handler{svc: svc}
}

// List handles GET /api/grammar: one page of topics, oldest first, each with all of its
// entries in order (see grammarservice.Page). Every query parameter is optional:
//
//	page      page number, from 1 (default 1)
//	pageSize  topics per page, 1 to 50 (default 10)
func (h *Handler) List(c *echo.Context) error {
	page, err := intParam(c, "page", 1)
	if err != nil {
		return err
	}
	pageSize, err := intParam(c, "pageSize", grammarservice.DefaultPageSize)
	if err != nil {
		return err
	}

	result, err := h.svc.List(c.Request().Context(), grammarservice.ListQuery{Page: page, PageSize: pageSize})
	switch {
	case errors.Is(err, grammarservice.ErrInvalidPage), errors.Is(err, grammarservice.ErrInvalidPageSize):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case err != nil:
		return err
	}
	return response.OK(c, result)
}

// intParam reads an integer query parameter, or returns def when it's absent.
func intParam(c *echo.Context, name string, def int) (int, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, echo.NewHTTPError(http.StatusBadRequest, name+" must be a whole number")
	}
	return n, nil
}
