// Package httpx renders the standard API response envelope mandated by the
// Constitution and centralizes error mapping for Gin handlers.
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/apperror"
)

// Envelope is the success response shape:
//
//	{ "success": true, "data": {...}, "message": "..." }
type Envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
	// Meta carries pagination/cursor info when present.
	Meta any `json:"meta,omitempty"`
}

// ErrorEnvelope is the error response shape:
//
//	{ "success": false, "error": { "code": "...", "message": "..." } }
type ErrorEnvelope struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

// ErrorBody holds the client-facing error fields.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Details optionally carries field-level validation errors.
	Details any `json:"details,omitempty"`
}

// OK writes a 200 success envelope.
func OK(c *gin.Context, data any, message string) {
	c.JSON(http.StatusOK, Envelope{Success: true, Data: data, Message: message})
}

// Created writes a 201 success envelope.
func Created(c *gin.Context, data any, message string) {
	c.JSON(http.StatusCreated, Envelope{Success: true, Data: data, Message: message})
}

// Paginated writes a 200 success envelope with pagination metadata.
func Paginated(c *gin.Context, data any, meta any, message string) {
	c.JSON(http.StatusOK, Envelope{Success: true, Data: data, Message: message, Meta: meta})
}

// Error renders any error as the standard error envelope, mapping typed
// application errors to their HTTP status and code.
func Error(c *gin.Context, err error) {
	ae := apperror.As(err)
	c.JSON(ae.HTTPStatus(), ErrorEnvelope{
		Success: false,
		Error:   ErrorBody{Code: string(ae.Code), Message: ae.Message},
	})
}

// ValidationError renders a 400 with field-level details.
func ValidationError(c *gin.Context, message string, details any) {
	c.JSON(http.StatusBadRequest, ErrorEnvelope{
		Success: false,
		Error:   ErrorBody{Code: string(apperror.CodeValidation), Message: message, Details: details},
	})
}

// Abort renders the error envelope and stops the middleware chain.
func Abort(c *gin.Context, err error) {
	ae := apperror.As(err)
	c.AbortWithStatusJSON(ae.HTTPStatus(), ErrorEnvelope{
		Success: false,
		Error:   ErrorBody{Code: string(ae.Code), Message: ae.Message},
	})
}
