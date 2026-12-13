// Package dictionary holds the HTTP handlers for /api/dictionary: they read the request, call
// the dictionary service and write responses. URLs are mapped in the route package.
package dictionary

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
	dictservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/dictionary"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

type Handler struct {
	svc        *dictservice.Service
	autofiller *dictservice.Autofiller
}

func NewHandler(svc *dictservice.Service, autofiller *dictservice.Autofiller) *Handler {
	return &Handler{svc: svc, autofiller: autofiller}
}

// List handles GET /api/dictionary. Every query parameter is optional:
//
//	page      page number, from 1 (default 1)
//	pageSize  entries per page, 1 to 100 (default 20)
//	sort      created_at_desc (default), created_at_asc, japanese_asc, english_asc,
//	          success_rate_asc or success_rate_desc
//	search    keep entries whose Japanese, reading or English contains this, ignoring case
//	tag       keep entries with this tag
func (h *Handler) List(c *echo.Context) error {
	page, err := intParam(c, "page", 1)
	if err != nil {
		return err
	}
	pageSize, err := intParam(c, "pageSize", dictservice.DefaultPageSize)
	if err != nil {
		return err
	}
	sort := repository.DictionarySort(c.QueryParam("sort"))
	if sort == "" {
		sort = repository.DefaultDictionarySort
	}

	result, err := h.svc.List(c.Request().Context(), dictservice.ListQuery{
		Page:     page,
		PageSize: pageSize,
		Sort:     sort,
		Search:   strings.TrimSpace(c.QueryParam("search")),
		Tag:      strings.TrimSpace(c.QueryParam("tag")),
	})
	switch {
	case errors.Is(err, dictservice.ErrInvalidPage), errors.Is(err, dictservice.ErrInvalidPageSize):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, dictservice.ErrInvalidSort):
		return echo.NewHTTPError(http.StatusBadRequest, "unknown sort "+strconv.Quote(string(sort)))
	case err != nil:
		return err
	}
	return response.OK(c, result)
}

// Create handles POST /api/dictionary: it adds the entry in the JSON body (see
// dictservice.NewEntry) and responds 201 with it as stored. japaneseText, hiragana and
// englishTranslation are required. A word that's already there (same Japanese and reading) is
// a 409.
func (h *Handler) Create(c *echo.Context) error {
	var req dictservice.NewEntry
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	entry, err := h.svc.Create(c.Request().Context(), req)
	switch {
	case errors.Is(err, dictservice.ErrMissingText), errors.Is(err, dictservice.ErrFuriganaMismatch):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrEntryExists):
		return echo.NewHTTPError(http.StatusConflict, repository.ErrEntryExists.Error())
	case err != nil:
		return err
	}
	return response.Created(c, entry)
}

// Update handles PATCH /api/dictionary/:id: it changes the fields in the JSON body (see
// dictservice.EntryUpdate) and responds with the whole entry as stored. Fields left out keep
// their values, so the quiz can send just {"attemptCount": n, "successCount": m}, and the edit
// form the word's details. An unknown ID is a 404, and Japanese and a reading that belong to
// another entry a 409.
func (h *Handler) Update(c *echo.Context) error {
	var req dictservice.EntryUpdate
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	entry, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	switch {
	case errors.Is(err, dictservice.ErrMissingText), errors.Is(err, dictservice.ErrFuriganaMismatch),
		errors.Is(err, dictservice.ErrInvalidCounts):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrEntryNotFound):
		return echo.NewHTTPError(http.StatusNotFound, repository.ErrEntryNotFound.Error())
	case errors.Is(err, repository.ErrEntryExists):
		return echo.NewHTTPError(http.StatusConflict, repository.ErrEntryExists.Error())
	case err != nil:
		return err
	}
	return response.OK(c, entry)
}

// Delete handles DELETE /api/dictionary/:id: it removes the entry and responds 204 with no body.
// An unknown ID is a 404.
func (h *Handler) Delete(c *echo.Context) error {
	err := h.svc.Delete(c.Request().Context(), c.Param("id"))
	switch {
	case errors.Is(err, repository.ErrEntryNotFound):
		return echo.NewHTTPError(http.StatusNotFound, repository.ErrEntryNotFound.Error())
	case err != nil:
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// Autofill handles POST /api/dictionary/autofill: it suggests the details of the word in the JSON
// body, {"japaneseText": "..."}, and responds with them (see dictservice.Suggestion). Nothing is
// saved. Text that isn't Japanese is a 400, and a word the AI doesn't recognise a 422. It's a 503
// if there's no AI key in the config, and a 502 if the AI fails.
func (h *Handler) Autofill(c *echo.Context) error {
	var req struct {
		JapaneseText string `json:"japaneseText"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	suggestion, err := h.autofiller.Suggest(c.Request().Context(), req.JapaneseText)
	switch {
	case errors.Is(err, dictservice.ErrInvalidWord):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, dictservice.ErrUnknownWord):
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, dictservice.ErrAutofillUnavailable):
		return echo.NewHTTPError(http.StatusServiceUnavailable, "").Wrap(err)
	case errors.Is(err, dictservice.ErrAutofillFailed):
		return echo.NewHTTPError(http.StatusBadGateway, "").Wrap(err)
	case err != nil:
		return err
	}
	return response.OK(c, suggestion)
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
