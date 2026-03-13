package response

import (
	"github.com/gofiber/fiber/v3"
)

// Status represents the response status
type Status string

const (
	StatusSuccess Status = "success"
	StatusError   Status = "error"
)

// SuccessResponse is a generic success response
type SuccessResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
	Meta   interface{} `json:"meta,omitempty"`
}

// ErrorResponse is a generic error response
type ErrorResponse struct {
	Status  string                 `json:"status"`
	Message string                 `json:"message"`
	Type    ErrorType              `json:"type,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// PaginatedResponse is a response with pagination info
type PaginatedResponse struct {
	Status string        `json:"status"`
	Data   interface{}   `json:"data"`
	Meta   PaginatedMeta `json:"meta"`
}

// PaginatedMeta contains pagination metadata
type PaginatedMeta struct {
	Page      int   `json:"page"`
	PageSize  int   `json:"page_size"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

// Success sends a success response
func Success(c fiber.Ctx, statusCode int, data interface{}) error {
	return c.Status(statusCode).JSON(SuccessResponse{
		Status: string(StatusSuccess),
		Data:   data,
	})
}

// SuccessWithMeta sends a success response with metadata
func SuccessWithMeta(c fiber.Ctx, statusCode int, data interface{}, meta interface{}) error {
	return c.Status(statusCode).JSON(SuccessResponse{
		Status: string(StatusSuccess),
		Data:   data,
		Meta:   meta,
	})
}

// SuccessPaginated sends a paginated success response
func SuccessPaginated(c fiber.Ctx, statusCode int, data interface{}, page, pageSize int, total int64) error {
	totalPage := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPage++
	}

	return c.Status(statusCode).JSON(PaginatedResponse{
		Status: string(StatusSuccess),
		Data:   data,
		Meta: PaginatedMeta{
			Page:      page,
			PageSize:  pageSize,
			Total:     total,
			TotalPage: totalPage,
		},
	})
}

// Error sends an error response
func Error(c fiber.Ctx, err *CustomError) error {
	errorResp := ErrorResponse{
		Status:  string(StatusError),
		Message: err.Message,
		Type:    err.Type,
	}

	if len(err.Details) > 0 {
		errorResp.Details = err.Details
	}

	return c.Status(err.GetStatusCode()).JSON(errorResp)
}

// ErrorMessage sends an error response with custom message
func ErrorMessage(c fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(ErrorResponse{
		Status:  string(StatusError),
		Message: message,
	})
}

// SendInternalServerError sends a 500 error
func SendInternalServerError(c fiber.Ctx, message string) error {
	err := NewInternalServerError(message)
	return Error(c, err)
}

// NotFound sends a 404 not found response
func NotFound(c fiber.Ctx, resource string) error {
	err := NewNotFoundError(resource)
	return Error(c, err)
}

// Unauthorized sends a 401 unauthorized response
func Unauthorized(c fiber.Ctx, message string) error {
	err := NewUnauthorizedError(message)
	return Error(c, err)
}

// Forbidden sends a 403 forbidden response
func Forbidden(c fiber.Ctx, message string) error {
	err := NewForbiddenError(message)
	return Error(c, err)
}

// BadRequest sends a 400 bad request response
func BadRequest(c fiber.Ctx, message string, details map[string]interface{}) error {
	err := NewValidationError(message, details)
	return Error(c, err)
}
