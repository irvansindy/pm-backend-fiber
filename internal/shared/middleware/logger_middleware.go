package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/logger"
)

// LoggerMiddleware logs HTTP requests and responses
func LoggerMiddleware(log *logger.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Start timer
		start := time.Now()

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Log request details
		log.Info("HTTP Request",
			log.String("method", c.Method()),
			log.String("path", c.Path()),
			log.Int("status", c.Response().StatusCode()),
			log.Duration("duration", duration),
		)

		return err
	}
}
