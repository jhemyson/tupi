package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDoSucceedsFirstAttempt(t *testing.T) {
	t.Parallel()
	r := New()
	attempts := 0
	err := r.Do(context.Background(), func() error {
		attempts++
		return nil
	})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}
}

func TestDoRetriesUntilSuccess(t *testing.T) {
	t.Parallel()
	r := New()
	attempts := 0
	err := r.Do(context.Background(), func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary")
		}
		return nil
	})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestDoStopsAfterMaxAttempts(t *testing.T) {
	t.Parallel()
	r := New(WithMaxAttempts(3), WithBudget(30*time.Second))
	attempts := 0
	err := r.Do(context.Background(), func() error {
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
	r := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := r.Do(ctx, func() error {
		return errors.New("should not reach")
	})
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestDoRespectsBudget(t *testing.T) {
	t.Parallel()
	r := New(WithMaxAttempts(100), WithBudget(100*time.Millisecond))
	start := time.Now()
	err := r.Do(context.Background(), func() error {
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

func TestDoWithCustomOptions(t *testing.T) {
	t.Parallel()
	r := New(WithMaxAttempts(2), WithBudget(10*time.Second))
	attempts := 0
	err := r.Do(context.Background(), func() error {
		attempts++
		return errors.New("fail")
	})
	if err == nil {
		t.Error("expected error, got nil")
	}
	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}

func TestRetrierInterfaceCompliance(t *testing.T) {
	t.Parallel()
	var _ Retrier = New()
}
