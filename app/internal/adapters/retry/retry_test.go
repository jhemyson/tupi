package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDoSucceedsFirstAttempt(t *testing.T) {
	t.Parallel()

	attempts := 0
	err := Do(context.Background(), DefaultConfig(), func() error {
		attempts++
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}
}

func TestDoRetriesUntilSuccess(t *testing.T) {
	t.Parallel()

	attempts := 0
	err := Do(context.Background(), DefaultConfig(), func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestDoStopsAfterMaxAttempts(t *testing.T) {
	t.Parallel()

	attempts := 0
	cfg := Config{MaxAttempts: 3, Budget: 30 * time.Second}
	err := Do(context.Background(), cfg, func() error {
		attempts++
		return errors.New("permanent")
	})

	if err == nil {
		t.Error("expected error, got nil")
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestDoRespectsContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Do(ctx, DefaultConfig(), func() error {
		return errors.New("should not reach")
	})

	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestDoRespectsBudget(t *testing.T) {
	t.Parallel()

	cfg := Config{MaxAttempts: 100, Budget: 100 * time.Millisecond}
	start := time.Now()

	err := Do(context.Background(), cfg, func() error {
		return errors.New("always fail")
	})

	elapsed := time.Since(start)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if elapsed > 2*time.Second {
		t.Errorf("expected to finish within budget, took %v", elapsed)
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if cfg.MaxAttempts != 3 {
		t.Errorf("expected MaxAttempts 3, got %d", cfg.MaxAttempts)
	}
	if cfg.Budget != 30*time.Second {
		t.Errorf("expected Budget 30s, got %v", cfg.Budget)
	}
}
