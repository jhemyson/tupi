package infra

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetrySuccess(t *testing.T) {
	t.Parallel()
	err := Retry(context.Background(), func() error { return nil }, 3, 5*time.Second)
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestRetryExhausted(t *testing.T) {
	t.Parallel()
	attempts := 0
	err := Retry(context.Background(), func() error {
		attempts++
		return errors.New("fail")
	}, 2, 10*time.Second)
	if err == nil {
		t.Error("expected error")
	}
	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}
