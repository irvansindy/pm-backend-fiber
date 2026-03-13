package response

import "errors"

// ErrorType defines the type of error
type ErrorType string

const (
	// Validation errors
	ValidationError ErrorType = "validation_error"

	// Authentication errors
	AuthenticationError ErrorType = "authentication_error"
	UnauthorizedError   ErrorType = "unauthorized_error"
	TokenExpiredError   ErrorType = "token_expired_error"

	// Authorization errors
	ForbiddenError ErrorType = "forbidden_error"

	// Resource errors
	NotFoundError      ErrorType = "not_found_error"
	ConflictError      ErrorType = "conflict_error"
	BadRequestError    ErrorType = "bad_request_error"
	UnprocessableError ErrorType = "unprocessable_error"

	// Server errors
	InternalServerError ErrorType = "internal_server_error"
	ServiceUnavailable  ErrorType = "service_unavailable_error"
)

// CustomError represents an application error with type and details
type CustomError struct {
	Type    ErrorType              `json:"type"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
	cause   error
}

// NewCustomError creates a new custom error
func NewCustomError(errType ErrorType, message string) *CustomError {
	return &CustomError{
		Type:    errType,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// NewCustomErrorWithCause creates a new custom error with original error cause
func NewCustomErrorWithCause(errType ErrorType, message string, cause error) *CustomError {
	return &CustomError{
		Type:    errType,
		Message: message,
		Details: make(map[string]interface{}),
		cause:   cause,
	}
}

// WithDetails adds details to the error
func (e *CustomError) WithDetails(details map[string]interface{}) *CustomError {
	e.Details = details
	return e
}

// WithDetail adds a single detail to the error
func (e *CustomError) WithDetail(key string, value interface{}) *CustomError {
	e.Details[key] = value
	return e
}

// Error implements the error interface
func (e *CustomError) Error() string {
	if e.cause != nil {
		return e.Message + ": " + e.cause.Error()
	}
	return e.Message
}

// Cause returns the original error cause
func (e *CustomError) Cause() error {
	return e.cause
}

// GetStatusCode returns HTTP status code based on error type
func (e *CustomError) GetStatusCode() int {
	switch e.Type {
	case ValidationError, BadRequestError, UnprocessableError:
		return 400
	case AuthenticationError:
		return 401
	case TokenExpiredError:
		return 401
	case UnauthorizedError, ForbiddenError:
		return 403
	case NotFoundError:
		return 404
	case ConflictError:
		return 409
	case ServiceUnavailable:
		return 503
	default:
		return 500
	}
}

// Common error constructors

// NewValidationError creates a validation error
func NewValidationError(message string, details map[string]interface{}) *CustomError {
	return NewCustomError(ValidationError, message).WithDetails(details)
}

// NewAuthenticationError creates an authentication error
func NewAuthenticationError(message string) *CustomError {
	return NewCustomError(AuthenticationError, message)
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(message string) *CustomError {
	return NewCustomError(UnauthorizedError, message)
}

// NewTokenExpiredError creates a token expired error
func NewTokenExpiredError() *CustomError {
	return NewCustomError(TokenExpiredError, "token has expired")
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(message string) *CustomError {
	return NewCustomError(ForbiddenError, message)
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *CustomError {
	return NewCustomError(NotFoundError, resource+" not found")
}

// NewConflictError creates a conflict error
func NewConflictError(message string) *CustomError {
	return NewCustomError(ConflictError, message)
}

// NewInternalServerError creates an internal server error
func NewInternalServerError(message string) *CustomError {
	return NewCustomError(InternalServerError, message)
}

// IsCustomError checks if an error is a CustomError
func IsCustomError(err error) bool {
	_, ok := err.(*CustomError)
	return ok
}

// AsCustomError converts an error to CustomError if possible
func AsCustomError(err error) *CustomError {
	var customErr *CustomError
	if errors.As(err, &customErr) {
		return customErr
	}
	return nil
}
