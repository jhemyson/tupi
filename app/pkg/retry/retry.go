// Package retry provides a budget-based retry mechanism with functional options.
//
// Unlike per-attempt timeouts, the budget model limits the total time
// spent across all attempts, preventing cascading delays.
package retry

import (
	"context"
	"time"
)

const (
	defaultMaxAttempts = 3
	defaultBudget      = 30 * time.Second
)

// Option configures retry behavior.
type Option func(*config)

type config struct {
	maxAttempts int
	budget      time.Duration
}

// WithMaxAttempts sets the maximum number of attempts before giving up.
func WithMaxAttempts(n int) Option {
	return func(c *config) {
		c.maxAttempts = n
	}
}

// WithBudget sets the total time allowed for all attempts combined.
func WithBudget(d time.Duration) Option {
	return func(c *config) {
		c.budget = d
	}
}

// Do executes fn with retry logic. It stops on first success, when the
// context is cancelled, when the maximum attempts are exhausted, or when
// the total budget runs out. Returns nil on success, or the last error.
//
// Defaults: 3 attempts, 30s budget. Override with WithMaxAttempts and WithBudget.
func Do(ctx context.Context, fn func() error, opts ...Option) error {
	cfg := config{
		maxAttempts: defaultMaxAttempts,
		budget:      defaultBudget,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	deadline := time.Now().Add(cfg.budget)
	var lastErr error

	for attempt := 0; attempt < cfg.maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if time.Now().After(deadline) {
			break
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		if attempt < cfg.maxAttempts-1 {
			backoff := time.Duration(attempt+1) * time.Second
			remaining := time.Until(deadline)
			if backoff > remaining {
				backoff = remaining
			}
			if backoff > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(backoff):
				}
			}
		}
	}

	return lastErr
}
