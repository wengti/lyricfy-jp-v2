// Package grammar holds the HTTP handlers for /api/grammar: they read the request, call the
// grammar service and write responses. URLs are mapped in the route package.
package grammar

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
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

// Create handles POST /api/grammar: it adds the topic in the JSON body (see
// grammarservice.NewTopic) with its entries and responds 201 with it as stored. The name and at
// least one entry, each with a question and an answer, are required, and at most 100 entries are
// allowed. A name that's already taken, ignoring case, is a 409.
func (h *Handler) Create(c *echo.Context) error {
	var req grammarservice.NewTopic
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	topic, err := h.svc.Create(c.Request().Context(), req)
	switch {
	case errors.Is(err, grammarservice.ErrMissingName), errors.Is(err, grammarservice.ErrNoEntries),
		errors.Is(err, grammarservice.ErrTooManyEntries), errors.Is(err, grammarservice.ErrMissingEntryText):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrTopicExists):
		return echo.NewHTTPError(http.StatusConflict, repository.ErrTopicExists.Error())
	case err != nil:
		return err
	}
	return response.Created(c, topic)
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
