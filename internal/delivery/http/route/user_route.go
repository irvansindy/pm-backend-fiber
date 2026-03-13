package route

import (
	"github.com/gofiber/fiber/v3"
	"github.com/irvansindy/pm-backend-fiber/internal/delivery/http/handler"
	"github.com/irvansindy/pm-backend-fiber/internal/domain/user"
)

// RegisterUserRoutes registers all user-related routes
func RegisterUserRoutes(api *fiber.Router, userHandler *handler.UserHandler) {
	users := (*api).Group("/users")

	// Public routes (no auth required)
	// These can be set up later

	// Protected routes (require authentication)
	users.Get("/me", userHandler.GetCurrentUser) // GET /api/v1/users/me - Get current user
	users.Get("/:id", userHandler.GetUserByID)   // GET /api/v1/users/:id - Get user by ID
	users.Get("", userHandler.ListUsers)         // GET /api/v1/users - List all users
	users.Post("", userHandler.CreateUser)       // POST /api/v1/users - Create user (admin only)
	users.Patch("/:id", userHandler.UpdateUser)  // PATCH /api/v1/users/:id - Update user
	users.Delete("/:id", userHandler.DeleteUser) // DELETE /api/v1/users/:id - Delete user
}

// RegisterUserHandlerWithService is a helper to create and register user routes
func RegisterUserHandlerWithService(api *fiber.Router, service user.Service) {
	userHandler := handler.NewUserHandler(service)
	RegisterUserRoutes(api, userHandler)
}
