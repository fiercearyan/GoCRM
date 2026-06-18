// Package apperror defines a typed application error that carries a stable
// machine-readable code, a human message, and an HTTP status. Domain and
// service layers return these so handlers can render the standard error
// envelope without leaking internals.
package apperror

import (
	"errors"
	"net/http"
)

// Code is a stable, machine-readable error identifier surfaced to clients.
type Code string

const (
	CodeValidation      Code = "VALIDATION_ERROR"
	CodeInvalidCreds    Code = "INVALID_CREDENTIALS"
	CodeUnauthenticated Code = "UNAUTHENTICATED"
	CodeForbidden       Code = "FORBIDDEN"
	CodeNotFound        Code = "NOT_FOUND"
	CodeConflict        Code = "CONFLICT"
	CodeRateLimited     Code = "RATE_LIMITED"
	CodeTokenExpired    Code = "TOKEN_EXPIRED"
	CodeTokenRevoked    Code = "TOKEN_REVOKED"
	CodeInternal        Code = "INTERNAL"
)

// Error is the typed application error.
type Error struct {
	Code    Code
	Message string
	// Status is the HTTP status to render. If 0, it is derived from Code.
	Status int
	// Err is an optional wrapped cause (never sent to the client).
	Err error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return string(e.Code) + ": " + e.Message + ": " + e.Err.Error()
	}
	return string(e.Code) + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Err }

// HTTPStatus resolves the HTTP status for this error.
func (e *Error) HTTPStatus() int {
	if e.Status != 0 {
		return e.Status
	}
	return statusForCode(e.Code)
}

// New builds an application error.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message, Status: statusForCode(code)}
}

// Wrap builds an application error wrapping a cause.
func Wrap(code Code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Status: statusForCode(code), Err: err}
}

// As extracts an *Error from err, or returns a generic internal error.
// Use in handlers to normalize any error into the envelope.
func As(err error) *Error {
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	return &Error{Code: CodeInternal, Message: "An unexpected error occurred", Status: http.StatusInternalServerError, Err: err}
}

func statusForCode(code Code) int {
	switch code {
	case CodeValidation:
		return http.StatusBadRequest
	case CodeInvalidCreds, CodeUnauthenticated, CodeTokenExpired, CodeTokenRevoked:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeRateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
