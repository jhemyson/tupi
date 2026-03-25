package infra

import (
	"context"
	"time"

	"github.com/jhemyson/emv-processor/pkg/retry"
)

// Retry wraps pkg/retry.Do with payment-specific defaults.
func Retry(ctx context.Context, fn func() error, maxAttempts int, budget time.Duration) error {
	return retry.Do(ctx, fn,
		retry.WithMaxAttempts(maxAttempts),
		retry.WithBudget(budget),
	)
}
