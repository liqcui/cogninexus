package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode represents an error code
type ErrorCode string

const (
	// Common errors
	ErrCodeInternal        ErrorCode = "INTERNAL_ERROR"
	ErrCodeInvalidRequest  ErrorCode = "INVALID_REQUEST"
	ErrCodeUnauthorized    ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden       ErrorCode = "FORBIDDEN"
	ErrCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrCodeConflict        ErrorCode = "CONFLICT"
	ErrCodeRateLimitExceeded ErrorCode = "RATE_LIMIT_EXCEEDED"

	// Authentication errors
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeTokenExpired       ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid       ErrorCode = "TOKEN_INVALID"

	// Resource errors
	ErrCodeResourceNotFound    ErrorCode = "RESOURCE_NOT_FOUND"
	ErrCodeResourceExists      ErrorCode = "RESOURCE_EXISTS"
	ErrCodeResourceUnavailable ErrorCode = "RESOURCE_UNAVAILABLE"
	ErrCodeQuotaExceeded       ErrorCode = "QUOTA_EXCEEDED"

	// GPU errors
	ErrCodeGPUNotFound       ErrorCode = "GPU_NOT_FOUND"
	ErrCodeGPUUnavailable    ErrorCode = "GPU_UNAVAILABLE"
	ErrCodeInsufficientGPUs  ErrorCode = "INSUFFICIENT_GPUS"
	ErrCodeGPUAllocationFailed ErrorCode = "GPU_ALLOCATION_FAILED"

	// Workflow errors
	ErrCodeWorkflowNotFound   ErrorCode = "WORKFLOW_NOT_FOUND"
	ErrCodeWorkflowFailed     ErrorCode = "WORKFLOW_FAILED"
	ErrCodeInvalidWorkflowSpec ErrorCode = "INVALID_WORKFLOW_SPEC"
)

// AppError represents an application error
type AppError struct {
	Code       ErrorCode         `json:"code"`
	Message    string            `json:"message"`
	Details    map[string]string `json:"details,omitempty"`
	HTTPStatus int               `json:"-"`
	Err        error             `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(key, value string) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]string)
	}
	e.Details[key] = value
	return e
}

// New creates a new AppError
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: getHTTPStatus(code),
	}
}

// Wrap wraps an error with an AppError
func Wrap(code ErrorCode, message string, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: getHTTPStatus(code),
		Err:        err,
	}
}

// getHTTPStatus maps error codes to HTTP status codes
func getHTTPStatus(code ErrorCode) int {
	switch code {
	case ErrCodeInvalidRequest, ErrCodeInvalidCredentials, ErrCodeInvalidWorkflowSpec:
		return http.StatusBadRequest
	case ErrCodeUnauthorized, ErrCodeTokenExpired, ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case ErrCodeForbidden, ErrCodeQuotaExceeded:
		return http.StatusForbidden
	case ErrCodeNotFound, ErrCodeResourceNotFound, ErrCodeGPUNotFound, ErrCodeWorkflowNotFound:
		return http.StatusNotFound
	case ErrCodeConflict, ErrCodeResourceExists:
		return http.StatusConflict
	case ErrCodeRateLimitExceeded:
		return http.StatusTooManyRequests
	case ErrCodeResourceUnavailable, ErrCodeGPUUnavailable, ErrCodeInsufficientGPUs:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// Common error constructors

// Internal creates an internal error
func Internal(message string, err error) *AppError {
	return Wrap(ErrCodeInternal, message, err)
}

// InvalidRequest creates an invalid request error
func InvalidRequest(message string) *AppError {
	return New(ErrCodeInvalidRequest, message)
}

// Unauthorized creates an unauthorized error
func Unauthorized(message string) *AppError {
	return New(ErrCodeUnauthorized, message)
}

// Forbidden creates a forbidden error
func Forbidden(message string) *AppError {
	return New(ErrCodeForbidden, message)
}

// NotFound creates a not found error
func NotFound(resource string) *AppError {
	return New(ErrCodeNotFound, fmt.Sprintf("%s not found", resource))
}

// Conflict creates a conflict error
func Conflict(message string) *AppError {
	return New(ErrCodeConflict, message)
}

// QuotaExceeded creates a quota exceeded error
func QuotaExceeded(resource string) *AppError {
	return New(ErrCodeQuotaExceeded, fmt.Sprintf("%s quota exceeded", resource))
}

// InsufficientGPUs creates an insufficient GPUs error
func InsufficientGPUs(requested, available int) *AppError {
	return New(ErrCodeInsufficientGPUs,
		fmt.Sprintf("insufficient GPUs: requested %d, available %d", requested, available))
}

// NewDatabaseError creates a database error
func NewDatabaseError(message string, err error) *AppError {
	return Wrap(ErrCodeInternal, fmt.Sprintf("database error: %s", message), err)
}

// NewValidationError creates a validation error
func NewValidationError(message string) *AppError {
	return New(ErrCodeInvalidRequest, message)
}

// NewInternalError creates an internal error
func NewInternalError(message string, err error) *AppError {
	return Wrap(ErrCodeInternal, message, err)
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *AppError {
	return New(ErrCodeNotFound, fmt.Sprintf("%s not found", resource))
}
