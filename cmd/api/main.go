package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/irvansindy/pm-backend-fiber/internal/config"
	"github.com/irvansindy/pm-backend-fiber/internal/delivery/http/route"
	"github.com/irvansindy/pm-backend-fiber/internal/infrastructure/database"
	"github.com/irvansindy/pm-backend-fiber/internal/infrastructure/repository"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/auth"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/logger"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/middleware"
	usecase "github.com/irvansindy/pm-backend-fiber/internal/usecase/user"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	log := logger.New(cfg.Logger.Level, cfg.Logger.Format)
	defer log.Close()

	log.Info("Starting PM Backend Fiber API",
		log.String("env", cfg.App.Env),
		log.String("app_name", cfg.App.Name),
		log.Int("port", cfg.App.Port),
	)

	// Initialize database connection
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	defer db.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize usecases
	userService := usecase.NewUserUsecase(userRepo)

	// Initialize JWT service
	jwtService := auth.NewJWTService(
		cfg.JWT.Secret,
		cfg.JWT.ExpirationHours,
		cfg.JWT.RefreshExpiration,
	)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:       cfg.App.Name,
		CaseSensitive: false,
	})

	// Global middleware
	app.Use(middleware.LoggerMiddleware(log))

	// Health check endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "PM Backend Fiber is running",
		})
	})

	// API v1 routes
	apiV1 := app.Group("/api/v1")

	// Protected routes (require authentication)
	protected := apiV1.Group("")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		// User routes
		route.RegisterUserHandlerWithService(&protected, userService)
	}

	// Start server
	listenAddr := fmt.Sprintf(":%d", cfg.App.Port)
	log.Info("Starting server",
		log.String("address", listenAddr),
	)

	if err := app.Listen(listenAddr); err != nil {
		log.Fatal("Failed to start server", err)
	}
}
