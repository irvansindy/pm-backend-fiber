package config

import "fmt"

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate App config
	if c.App.Name == "" {
		return fmt.Errorf("APP_NAME is required")
	}
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535, got %d", c.App.Port)
	}

	// Validate Database config
	if c.Database.Host == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.Database.Port <= 0 || c.Database.Port > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535, got %d", c.Database.Port)
	}
	if c.Database.User == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.Database.Name == "" {
		return fmt.Errorf("DB_NAME is required")
	}

	// Validate JWT config
	if c.JWT.Secret == "" || c.JWT.Secret == "your-secret-key" {
		if c.App.Env == "production" {
			return fmt.Errorf("JWT_SECRET must be set and different from default in production")
		}
	}
	if c.JWT.ExpirationHours <= 0 {
		return fmt.Errorf("JWT_EXPIRATION_HOURS must be greater than 0")
	}

	// Validate Logger config
	if c.Logger.Level == "" {
		return fmt.Errorf("LOG_LEVEL is required")
	}
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
		"fatal": true,
		"panic": true,
	}
	if !validLevels[c.Logger.Level] {
		return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error, fatal, panic, got %s", c.Logger.Level)
	}

	return nil
}
