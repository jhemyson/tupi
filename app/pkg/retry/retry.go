// Package retry provides a budget-based retry mechanism.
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

// Retrier executes a function with retry logic.
type Retrier interface {
	Do(ctx context.Context, fn func() error) error
}

type retrier struct {
	maxAttempts int
	budget      time.Duration
}

var _ Retrier = (*retrier)(nil)

// Option configures a Retrier at construction time.
type Option func(*retrier)

// WithMaxAttempts sets the maximum number of attempts before giving up.
func WithMaxAttempts(n int) Option {
	return func(r *retrier) { r.maxAttempts = n }
}

// WithBudget sets the total time allowed for all attempts combined.
func WithBudget(d time.Duration) Option {
	return func(r *retrier) { r.budget = d }
}

// New creates a Retrier with the given options.
// Defaults: 3 attempts, 30s budget.
func New(opts ...Option) Retrier {
	r := &retrier{
		maxAttempts: defaultMaxAttempts,
		budget:      defaultBudget,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Do executes fn with retry logic. It stops on first success, when the
// context is cancelled, when the maximum attempts are exhausted, or when
// the total budget runs out. Returns nil on success, or the last error.
func (r *retrier) Do(ctx context.Context, fn func() error) error {
	deadline := time.Now().Add(r.budget)
	var lastErr error

	for attempt := 0; attempt < r.maxAttempts; attempt++ {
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

		if attempt < r.maxAttempts-1 {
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
