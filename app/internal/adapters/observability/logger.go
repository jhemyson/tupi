package observability

import (
	"context"
	"log/slog"
	"os"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// SlogLogger implements ports.Logger using Go's structured logging (slog).
type SlogLogger struct {
	logger *slog.Logger
}

var _ ports.Logger = (*SlogLogger)(nil)

// NewSlogLogger creates a new SlogLogger with JSON output at the given level.
func NewSlogLogger(level string) *SlogLogger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return &SlogLogger{logger: slog.New(handler)}
}

// Info logs an informational message with optional key-value pairs.
func (l *SlogLogger) Info(_ context.Context, msg string, args ...any) {
	l.logger.Info(msg, args...)
}

// Error logs an error message with optional key-value pairs.
func (l *SlogLogger) Error(_ context.Context, msg string, args ...any) {
	l.logger.Error(msg, args...)
}

// Warn logs a warning message with optional key-value pairs.
func (l *SlogLogger) Warn(_ context.Context, msg string, args ...any) {
	l.logger.Warn(msg, args...)
}
