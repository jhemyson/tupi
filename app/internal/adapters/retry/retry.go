package retry

import (
	"context"
	"time"
)

// Config holds retry parameters.
type Config struct {
	// MaxAttempts is the maximum number of attempts before giving up.
	MaxAttempts int

	// Budget is the total time allowed for all attempts combined.
	Budget time.Duration
}

// DefaultConfig returns sensible retry defaults: 3 attempts within 30 seconds.
func DefaultConfig() Config {
	return Config{
		MaxAttempts: 3,
		Budget:      30 * time.Second,
	}
}

// Do executes fn up to cfg.MaxAttempts times, stopping early if the context
// is cancelled or the total budget is exhausted. Returns nil on first success,
// or the last error if all attempts fail.
func Do(ctx context.Context, cfg Config, fn func() error) error {
	deadline := time.Now().Add(cfg.Budget)
	var lastErr error

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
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

		if attempt < cfg.MaxAttempts-1 {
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
