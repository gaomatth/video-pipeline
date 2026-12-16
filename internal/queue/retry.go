package queue

import (
	"context"
	"time"
)

func Do(ctx context.Context, p Policy, op func(context.Context) error) {

}

// retry policy
type Policy struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
}
