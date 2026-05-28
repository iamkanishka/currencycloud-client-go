// Package auth manages the Currencycloud authentication token lifecycle.
package auth

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"time"

	"github.com/iamkanishka/currencycloud-client-go/domain/shared"
	"github.com/iamkanishka/currencycloud-client-go/infrastructure/config"
)

// WithRetry executes fn with exponential backoff + full jitter, retrying only
// on transient errors. Non-retryable errors are returned immediately.
func WithRetry(ctx context.Context, cfg *config.Config, sess *Session, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := jitteredDelay(attempt-1, cfg)
			var rateErr *shared.TooManyRequestsError
			if errors.As(lastErr, &rateErr) {
				if ra := time.Duration(rateErr.RetryAfter) * time.Second; ra > delay {
					delay = ra
				}
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		err := fn()
		if err == nil {
			return nil
		}
		var authErr *shared.AuthenticationError
		if errors.As(err, &authErr) && sess != nil {
			sess.Invalidate()
		}
		if !shared.IsRetryable(err) {
			return err
		}
		lastErr = err
	}
	return lastErr
}

func jitteredDelay(attempt int, cfg *config.Config) time.Duration {
	base := float64(cfg.RetryBaseDelay)
	retryMax := float64(cfg.RetryMaxDelay)
	capped := math.Min(retryMax, base*math.Pow(2, float64(attempt)))
	return time.Duration(rand.Float64() * capped) //nolint:gosec
}
