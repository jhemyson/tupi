package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/jhemyson/emv-processor/internal/ports"
)

func TestSlogLoggerImplementsInterface(t *testing.T) {
	var _ ports.Logger = (*SlogLogger)(nil)
}

func TestSlogLoggerInfo(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
	logger := &SlogLogger{logger: slog.New(handler)}

	logger.Info(context.Background(), "test message", "key", "value")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse JSON log: %v", err)
	}

	if entry["msg"] != "test message" {
		t.Errorf("expected msg 'test message', got %v", entry["msg"])
	}
	if entry["key"] != "value" {
		t.Errorf("expected key 'value', got %v", entry["key"])
	}
	if entry["level"] != "INFO" {
		t.Errorf("expected level INFO, got %v", entry["level"])
	}
}

func TestSlogLoggerError(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError})
	logger := &SlogLogger{logger: slog.New(handler)}

	logger.Error(context.Background(), "error occurred", "code", 500)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse JSON log: %v", err)
	}

	if entry["level"] != "ERROR" {
		t.Errorf("expected level ERROR, got %v", entry["level"])
	}
}

func TestSlogLoggerWarn(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})
	logger := &SlogLogger{logger: slog.New(handler)}

	logger.Warn(context.Background(), "warning", "detail", "something")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse JSON log: %v", err)
	}

	if entry["level"] != "WARN" {
		t.Errorf("expected level WARN, got %v", entry["level"])
	}
}

func TestNewSlogLoggerLevels(t *testing.T) {
	t.Parallel()

	tests := []string{"debug", "info", "warn", "error", "unknown"}
	for _, level := range tests {
		t.Run(level, func(t *testing.T) {
			t.Parallel()
			logger := NewSlogLogger(level)
			if logger == nil {
				t.Error("expected non-nil logger")
			}
		})
	}
}
