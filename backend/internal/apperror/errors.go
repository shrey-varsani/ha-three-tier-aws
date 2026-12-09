package apperror

import (
	"context"
	"errors"
	"net/http"
)

// Standard machine-readable error codes returned by the API.
const (
	CodeInvalidInput       = "INVALID_INPUT"
	CodeNotFound           = "NOT_FOUND"
	CodeConflict           = "CONFLICT"
	CodeInternal           = "INTERNAL_ERROR"
	CodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	CodeRequestTimeout     = "REQUEST_TIMEOUT"
)

// AppError represents a structured domain/application error that maps cleanly
// to an HTTP response without leaking internal implementation details.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Details    any    `json:"details,omitempty"`
	StatusCode int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// BadRequest creates a 400 error for invalid client payloads or parameters.
func BadRequest(message string, details any) *AppError {
	return &AppError{
		Code:       CodeInvalidInput,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusBadRequest,
	}
}

// NotFound creates a 404 error when a requested resource does not exist.
func NotFound(message string) *AppError {
	return &AppError{
		Code:       CodeNotFound,
		Message:    message,
		StatusCode: http.StatusNotFound,
	}
}

// Conflict creates a 409 error for state or uniqueness conflicts.
func Conflict(message string, err error) *AppError {
	return &AppError{
		Code:       CodeConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
		Err:        err,
	}
}

// Internal wraps unexpected internal failures as a 500 error.
func Internal(message string, err error) *AppError {
	return &AppError{
		Code:       CodeInternal,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

// ServiceUnavailable creates a 503 error when a critical dependency is down.
func ServiceUnavailable(message string, err error) *AppError {
	return &AppError{
		Code:       CodeServiceUnavailable,
		Message:    message,
		StatusCode: http.StatusServiceUnavailable,
		Err:        err,
	}
}

// Timeout creates a 504 error when an operation exceeds its deadline.
func Timeout(message string, err error) *AppError {
	return &AppError{
		Code:       CodeRequestTimeout,
		Message:    message,
		StatusCode: http.StatusGatewayTimeout,
		Err:        err,
	}
}

// FromError converts any error into an *AppError suitable for HTTP serialization.
func FromError(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout("request timed out", err)
	}

	return Internal("an unexpected internal error occurred", err)
}
