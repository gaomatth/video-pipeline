package retry

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

func Do(ctx context.Context, p Policy, op func(context.Context) error) error {
	attempts := p.MaxAttempts

	// policy default settings
	if p.MaxAttempts <= 0 {
		attempts = 1
	}

	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		var attemptCtx context.Context
		var cancel context.CancelFunc
		var currentDelay time.Duration

		// InitialDelay * 2^(attempt-1); a shift avoids float math
		currentDelay = p.InitialDelay << (attempt - 1)
		if p.MaxDelay > 0 {
			currentDelay = min(currentDelay, p.MaxDelay)
		}

		if p.AttemptTimeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, p.AttemptTimeout)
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

		d := 1
		time.After(time.Duration(rand.Int64N(int64(d)))) // math/rand/v2: random in [0, d)

		select {
		case <-ctx.Done():
			return ctx.Err() // caller gave up or the deadline passed
		case <-time.After(currentDelay):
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
