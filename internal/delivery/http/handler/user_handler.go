package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/irvansindy/pm-backend-fiber/internal/domain/user"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/response"
)

// UserHandler handles user HTTP requests
type UserHandler struct {
	service user.Service
}

// NewUserHandler creates a new user handler
func NewUserHandler(service user.Service) *UserHandler {
	return &UserHandler{service: service}
}

// GetCurrentUser retrieves the current authenticated user
// @Summary Get current user profile
// @Description Get the profile of the currently authenticated user
// @Tags User
// @Security Bearer
// @Produce json
// @Success 200 {object} response.SuccessResponse{data=user.UserResponse}
// @Failure 401 {object} response.ErrorResponse
// @Router /users/me [get]
func (h *UserHandler) GetCurrentUser(c fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return response.Unauthorized(c, "unauthorized")
	}

	// Get user from service
	currentUser, err := h.service.GetUserByID(c.Context(), userID)
	if err != nil {
		// Check if it's a custom error
		if custErr := response.AsCustomError(err); custErr != nil {
			return response.Error(c, custErr)
		}
		return response.SendInternalServerError(c, "failed to fetch user")
	}

	// Return success response
	return response.Success(c, fiber.StatusOK, currentUser.ToResponse())
}

// GetUserByID retrieves a user by ID
// @Summary Get user by ID
// @Description Get a user profile by their ID
// @Tags User
// @Security Bearer
// @Param id path int true "User ID"
// @Produce json
// @Success 200 {object} response.SuccessResponse{data=user.UserResponse}
// @Failure 404 {object} response.ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c fiber.Ctx) error {
	// Parse user ID from path
	idStr := c.Params("id")
	idUint64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid user id", map[string]interface{}{
			"user_id": "must be a valid integer",
		})
	}
	id := uint(idUint64)

	// Get user from service
	foundUser, err := h.service.GetUserByID(c.Context(), id)
	if err != nil {
		// Check if it's a custom error
		if custErr := response.AsCustomError(err); custErr != nil {
			return response.Error(c, custErr)
		}
		return response.SendInternalServerError(c, "failed to fetch user")
	}

	// Return success response
	return response.Success(c, fiber.StatusOK, foundUser.ToResponse())
}

// ListUsers retrieves all users with pagination
// @Summary List all users
// @Description Get a list of all users with pagination
// @Tags User
// @Security Bearer
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Produce json
// @Success 200 {object} response.PaginatedResponse{data=[]user.UserResponse}
// @Router /users [get]
func (h *UserHandler) ListUsers(c fiber.Ctx) error {
	// Parse query parameters
	pageStr := c.Query("page", "1")
	pageSizeStr := c.Query("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	// Get users from service
	users, total, err := h.service.ListUsers(c.Context(), page, pageSize)
	if err != nil {
		return response.SendInternalServerError(c, "failed to fetch users")
	}

	// Convert to response DTOs
	var userResponses []*user.UserResponse
	for _, u := range users {
		userResponses = append(userResponses, u.ToResponse())
	}

	// Return paginated response
	return response.SuccessPaginated(c, fiber.StatusOK, userResponses, page, pageSize, total)
}

// CreateUser creates a new user (Admin only)
// @Summary Create a new user
// @Description Create a new user account
// @Tags User
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body user.CreateUserDTO true "Create user request"
// @Success 201 {object} response.SuccessResponse{data=user.UserResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /users [post]
func (h *UserHandler) CreateUser(c fiber.Ctx) error {
	var req user.CreateUserDTO
	if err := c.Bind().JSON(&req); err != nil {
		return response.BadRequest(c, "invalid request body", map[string]interface{}{
			"body": err.Error(),
		})
	}

	// Create user using service
	createdUser, err := h.service.CreateUser(c.Context(), &req)
	if err != nil {
		// Check if it's a custom error
		if custErr := response.AsCustomError(err); custErr != nil {
			return response.Error(c, custErr)
		}
		return response.SendInternalServerError(c, "failed to create user")
	}

	// Return success response with 201 status
	return response.Success(c, fiber.StatusCreated, createdUser.ToResponse())
}

// UpdateUser updates a user
// @Summary Update user
// @Description Update an existing user
// @Tags User
// @Security Bearer
// @Param id path int true "User ID"
// @Accept json
// @Produce json
// @Param request body user.UpdateUserDTO true "Update user request"
// @Success 200 {object} response.SuccessResponse{data=user.UserResponse}
// @Failure 404 {object} response.ErrorResponse
// @Router /users/{id} [patch]
func (h *UserHandler) UpdateUser(c fiber.Ctx) error {
	// Parse user ID from path
	idStr := c.Params("id")
	idUint64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid user id", map[string]interface{}{
			"user_id": "must be a valid integer",
		})
	}
	id := uint(idUint64)

	var req user.UpdateUserDTO
	if err := c.Bind().JSON(&req); err != nil {
		return response.BadRequest(c, "invalid request body", map[string]interface{}{
			"body": err.Error(),
		})
	}

	// Update user using service
	updatedUser, err := h.service.UpdateUser(c.Context(), id, &req)
	if err != nil {
		// Check if it's a custom error
		if custErr := response.AsCustomError(err); custErr != nil {
			return response.Error(c, custErr)
		}
		return response.SendInternalServerError(c, "failed to update user")
	}

	// Return success response
	return response.Success(c, fiber.StatusOK, updatedUser.ToResponse())
}

// DeleteUser deletes a user
// @Summary Delete user
// @Description Delete an existing user
// @Tags User
// @Security Bearer
// @Param id path int true "User ID"
// @Produce json
// @Success 200 {object} response.SuccessResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c fiber.Ctx) error {
	// Parse user ID from path
	idStr := c.Params("id")
	idUint64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid user id", map[string]interface{}{
			"user_id": "must be a valid integer",
		})
	}
	id := uint(idUint64)

	// Delete user using service
	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		// Check if it's a custom error
		if custErr := response.AsCustomError(err); custErr != nil {
			return response.Error(c, custErr)
		}
		return response.SendInternalServerError(c, "failed to delete user")
	}

	// Return success response with empty data
	return response.Success(c, fiber.StatusOK, map[string]string{
		"message": "user deleted successfully",
	})
}
