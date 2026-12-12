package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/system"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentation"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/usecase"
)

var (
	// ErrInvalidParam is returned by URL and query parsers for a malformed
	// parameter value.
	ErrInvalidParam = errors.New("invalid parameter")
	// ErrInvalidBody is returned by [Decode] when a JSON request body cannot
	// be decoded.
	ErrInvalidBody = errors.New("invalid request body")

	// badRequestErrors are domain and transport errors that map to HTTP 400.
	badRequestErrors = []error{
		ErrInvalidParam,
		ErrInvalidBody,
		equipment.ErrInvalidProfile,
		recipe.ErrInvalidRecipe,
		batch.ErrInvalidBatch,
		batch.ErrInvalidLog,
		hop.ErrUnknownMethod,
		carbonation.ErrUnknownSugar,
		system.ErrUnknownSystem,
		fermentation.ErrNotEnoughReadings,
		fermentation.ErrNotFermenting,
	}
)

type (
	// Responder renders use case results as JSON and maps their errors to HTTP
	// statuses, logging the ones that are the server's fault.
	Responder struct {
		logger *slog.Logger
	}

	errorBody struct {
		Error string `json:"error"`
	}
)

// NewResponder returns a Responder that logs unexpected errors to logger.
func NewResponder(logger *slog.Logger) *Responder {
	return &Responder{
		logger: logger,
	}
}

// Respond renders value as JSON with status 200, or the error err maps to.
func (rs Responder) Respond(w http.ResponseWriter, r *http.Request, value any, err error) {
	if err != nil {
		rs.Error(w, r, err)
		return
	}

	render.JSON(w, r, value)
}

// RespondStatus renders value as JSON with status, or the error err maps to.
func (rs Responder) RespondStatus(w http.ResponseWriter, r *http.Request, status int, value any, err error) {
	if err != nil {
		rs.Error(w, r, err)
		return
	}

	render.Status(r, status)
	render.JSON(w, r, value)
}

// NoContent responds with status 204, or the error err maps to.
func (rs Responder) NoContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		rs.Error(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Error renders err as a JSON body: 400 for an invalid parameter, body or
// domain input, 404 for a missing record, 409 for a record still in use, and
// 500 for anything else.
func (rs Responder) Error(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case isBadRequest(err):
		rs.write(w, r, http.StatusBadRequest, err.Error())
	case errors.Is(err, usecase.ErrNotFound):
		rs.write(w, r, http.StatusNotFound, "not found")
	case errors.Is(err, usecase.ErrInUse):
		rs.write(w, r, http.StatusConflict, err.Error())
	default:
		rs.logger.ErrorContext(r.Context(), "request failed",
			"method", r.Method, "path", r.URL.Path, "error", err)
		rs.write(w, r, http.StatusInternalServerError, "internal error")
	}
}

func (rs Responder) write(w http.ResponseWriter, r *http.Request, status int, message string) {
	render.Status(r, status)
	render.JSON(w, r, errorBody{Error: message})
}

// RespondList is [Responder.Respond] for slices: a nil slice renders as [],
// never null, so clients can iterate without a nil check.
func RespondList[T any](rs *Responder, w http.ResponseWriter, r *http.Request, items []T, err error) {
	if items == nil {
		items = []T{}
	}

	rs.Respond(w, r, items, err)
}

// Decode reads a JSON request body into a value of type T. It returns an error
// wrapping [ErrInvalidBody] when the body cannot be decoded.
func Decode[T any](r *http.Request) (T, error) {
	var body T
	if err := render.DecodeJSON(r.Body, &body); err != nil {
		return body, fmt.Errorf("%w: %w", ErrInvalidBody, err)
	}

	return body, nil
}

// URLInt64 parses the URL parameter name as a positive int64 ID.
func URLInt64(r *http.Request, name string) (int64, error) {
	return parsePositiveInt64(name, chi.URLParam(r, name))
}

// URLInt parses the URL parameter name as a non-negative integer index.
func URLInt(r *http.Request, name string) (int, error) {
	return parseNonNegativeInt(name, chi.URLParam(r, name))
}

// QueryInt64 parses the optional query parameter name as a positive int64 ID.
// It returns nil when the parameter is absent.
func QueryInt64(r *http.Request, name string) (*int64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil //nolint:nilnil // absent is a valid answer, distinct from a parsed ID
	}

	value, err := parsePositiveInt64(name, raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

// ParseDate parses a JSON date ("2026-12-14") into the day at midnight UTC
// the batch keeps its dates in. An empty raw is not given: it returns the
// zero time. A malformed date or one that is not on the calendar returns an
// error wrapping [ErrInvalidBody] naming field.
func ParseDate(field, raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}

	day, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s must be a date as YYYY-MM-DD", ErrInvalidBody, field)
	}

	return batch.Date(day), nil
}

func isBadRequest(err error) bool {
	for _, target := range badRequestErrors {
		if errors.Is(err, target) {
			return true
		}
	}

	return false
}

func parsePositiveInt64(name, raw string) (int64, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%w: %s must be a positive integer", ErrInvalidParam, name)
	}

	return value, nil
}

func parseNonNegativeInt(name, raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("%w: %s must be a non-negative integer", ErrInvalidParam, name)
	}

	return value, nil
}
