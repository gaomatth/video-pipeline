package internal

import (
	"context"
	"fmt"
	"time"
)

func Do(ctx context.Context, p Policy, op func(context.Context) error) error {
	attempts := p.MaxAttempts
	timeout := p.AttemptTimeout
	currentDelay := p.InitialDelay

	// policy default settings
	if p.MaxAttempts <= 0 {
		attempts = 1
	}

	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		var attemptCtx context.Context
		var cancel context.CancelFunc
		currentDelay *= 2 ^ (attempt - 1)

		if timeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, timeout)
		} else {
			attemptCtx, cancel = ctx, func() {}
		}

		err = op(attemptCtx)
		cancel()

		if err == nil {
			return nil
		}

		if attempt == attempts {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err() // caller gave up or the deadline passed
		case <-time.After(p.InitialDelay):
			// waited long enough, loop again
		}

	}

	return fmt.Errorf("failed after %d attempts: %w", attempts, err)
}

// retry policy
type Policy struct {
	MaxAttempts    int
	AttemptTimeout time.Duration
	InitialDelay   time.Duration
	MaxDelay       time.Duration
}
