// Package httpx holds the error model and HTTP middleware shared by all routes.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/gits/atlas/api/internal/db"
)

// ErrorResponse is the body of every non-2xx response.
type ErrorResponse struct {
	Message    string `json:"error" example:"Not found"`
	StatusCode int    `json:"statusCode" example:"404"`
	headers    http.Header
}

func (e *ErrorResponse) Error() string           { return e.Message }
func (e *ErrorResponse) GetStatus() int          { return e.StatusCode }
func (e *ErrorResponse) GetHeaders() http.Header { return e.headers }

func NewError(status int, message string) *ErrorResponse {
	return &ErrorResponse{Message: message, StatusCode: status}
}

func BadRequest(message string) error   { return NewError(http.StatusBadRequest, message) }
func Unauthorized(message string) error { return NewError(http.StatusUnauthorized, message) }
func Forbidden(message string) error    { return NewError(http.StatusForbidden, message) }
func NotFound(message string) error     { return NewError(http.StatusNotFound, message) }

func TooManyRequests() error {
	err := NewError(http.StatusTooManyRequests, "Too many requests, try again later")
	err.headers = http.Header{"Retry-After": {"60"}}
	return err
}

// Install makes huma produce ErrorResponse for every error it generates
// (validation, malformed bodies, …) and tunes schema generation. It must run
// before operations are registered.
func Install() {
	huma.NewError = humaError
	huma.NewErrorWithContext = func(_ huma.Context, status int, message string, errs ...error) huma.StatusError {
		return humaError(status, message, errs...)
	}
	huma.DefaultArrayNullable = false
}

func humaError(status int, message string, errs ...error) huma.StatusError {
	if status == http.StatusUnprocessableEntity {
		status = http.StatusBadRequest
	}
	if status >= http.StatusInternalServerError {
		if len(errs) > 0 {
			slog.Error("internal error", "error", errors.Join(errs...))
		}
		return NewError(status, "Internal server error")
	}
	details := make([]string, 0, len(errs))
	for _, err := range errs {
		var detail *huma.ErrorDetail
		switch {
		case errors.As(err, &detail):
			location := strings.TrimPrefix(detail.Location, "body.")
			details = append(details, location+": "+detail.Message)
		case err != nil:
			details = append(details, err.Error())
		}
	}
	if len(details) > 0 {
		sort.Strings(details)
		message = strings.Join(details, "; ")
	}
	if message == "" {
		message = http.StatusText(status)
	}
	return NewError(status, message)
}

// FromError maps an error returned by a handler or repository to the API
// error model. Unknown errors are logged and hidden behind a generic 500.
func FromError(err error) error {
	var status huma.StatusError
	if errors.As(err, &status) {
		return status
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return NewError(http.StatusConflict, "Email already registered")
		default:
			return NewError(http.StatusConflict, "Resource already exists")
		}
	}
	switch {
	case errors.Is(err, db.ErrUnavailable):
		return NewError(http.StatusServiceUnavailable, "Service unavailable")
	case errors.Is(err, context.DeadlineExceeded):
		return NewError(http.StatusRequestTimeout, "Request timeout")
	}
	slog.Error("internal error", "error", err)
	return NewError(http.StatusInternalServerError, "Internal server error")
}

// WriteError writes the error model outside of huma (plain handlers, middleware).
func WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(NewError(status, message))
}
