package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap logger with additional functionality
type Logger struct {
	*zap.Logger
}

// New creates a new logger instance
func New(level string, format string) *Logger {
	var zapConfig zap.Config

	// Parse log level
	logLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		logLevel = zapcore.InfoLevel
	}

	// Create config based on format
	if format == "json" {
		zapConfig = zap.NewProductionConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(logLevel)
	} else {
		zapConfig = zap.NewDevelopmentConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(logLevel)
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	zapConfig.OutputPaths = []string{"stdout"}
	zapConfig.ErrorOutputPaths = []string{"stderr"}

	logger, err := zapConfig.Build()
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}

	return &Logger{logger}
}

// Debug logs a debug message with fields
func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.Logger.Debug(msg, fields...)
}

// Info logs an info message with fields
func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.Logger.Info(msg, fields...)
}

// Warn logs a warning message with fields
func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.Logger.Warn(msg, fields...)
}

// Error logs an error message with fields
func (l *Logger) Error(msg string, err error, fields ...zap.Field) {
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	l.Logger.Error(msg, fields...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, err error, fields ...zap.Field) {
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	l.Logger.Fatal(msg, fields...)
}

// WithRequest returns a logger with request context
func (l *Logger) WithRequest(requestID string, method string, path string) *Logger {
	return &Logger{
		l.Logger.With(
			zap.String("request_id", requestID),
			zap.String("method", method),
			zap.String("path", path),
		),
	}
}

// WithUser returns a logger with user context
func (l *Logger) WithUser(userID uint, email string) *Logger {
	return &Logger{
		l.Logger.With(
			zap.Uint("user_id", userID),
			zap.String("email", email),
		),
	}
}

// WithError returns a logger with error context
func (l *Logger) WithError(err error) *Logger {
	return &Logger{l.Logger.With(zap.Error(err))}
}

// String returns a string representation of the logger
func (l *Logger) String(key string, value string) zap.Field {
	return zap.String(key, value)
}

// Int returns an int representation
func (l *Logger) Int(key string, value int) zap.Field {
	return zap.Int(key, value)
}

// Duration returns a duration field
func (l *Logger) Duration(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}

// Uint returns a uint representation
func (l *Logger) Uint(key string, value uint) zap.Field {
	return zap.Uint(key, value)
}

// Any returns any value as a field
func (l *Logger) Any(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}

// Close closes the logger and flushes any buffered messages
func (l *Logger) Close() error {
	return l.Logger.Sync()
}

// Printf implements Printf interface for compatibility
func (l *Logger) Printf(msg string, args ...interface{}) {
	l.Info(fmt.Sprintf(msg, args...))
}
