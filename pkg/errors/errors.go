package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents an application error with HTTP status
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Common errors
var (
	ErrNotFound           = NewAppError(http.StatusNotFound, "Resource not found", nil)
	ErrUnauthorized       = NewAppError(http.StatusUnauthorized, "Unauthorized", nil)
	ErrForbidden          = NewAppError(http.StatusForbidden, "Access denied", nil)
	ErrBadRequest         = NewAppError(http.StatusBadRequest, "Bad request", nil)
	ErrInternalServer     = NewAppError(http.StatusInternalServerError, "Internal server error", nil)
	ErrConflict           = NewAppError(http.StatusConflict, "Resource already exists", nil)
	ErrValidation         = NewAppError(http.StatusUnprocessableEntity, "Validation error", nil)
	ErrInvalidCredentials = NewAppError(http.StatusUnauthorized, "Invalid email or password", nil)
	ErrTokenExpired       = NewAppError(http.StatusUnauthorized, "Token has expired", nil)
	ErrInvalidToken       = NewAppError(http.StatusUnauthorized, "Invalid token", nil)
)

// NotFound creates a not found error with custom message
func NotFound(resource string) *AppError {
	return NewAppError(http.StatusNotFound, fmt.Sprintf("%s not found", resource), nil)
}

// BadRequest creates a bad request error with custom message
func BadRequest(message string) *AppError {
	return NewAppError(http.StatusBadRequest, message, nil)
}

// Validation creates a validation error with custom message
func Validation(message string) *AppError {
	return NewAppError(http.StatusUnprocessableEntity, message, nil)
}

// Conflict creates a conflict error with custom message
func Conflict(message string) *AppError {
	return NewAppError(http.StatusConflict, message, nil)
}

// InternalServer creates an internal server error with wrapped error
func InternalServer(err error) *AppError {
	return NewAppError(http.StatusInternalServerError, "Internal server error", err)
}

// Unauthorized creates an unauthorized error with custom message
func Unauthorized(message string) *AppError {
	return NewAppError(http.StatusUnauthorized, message, nil)
}

// Forbidden creates a forbidden error with custom message
func Forbidden(message string) *AppError {
	return NewAppError(http.StatusForbidden, message, nil)
}

// Is checks if target error is of type AppError
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As attempts to convert error to AppError
func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
