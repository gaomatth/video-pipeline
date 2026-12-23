package retry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestDo(t *testing.T) {
	errBoom := errors.New("boom")

	tests := []struct {
		name        string
		policy      Policy
		failures    int // op fails this many times, then succeeds
		wantCalls   int
		wantErr     bool
		wantElapsed time.Duration
	}{
		{name: "succeeds first try", policy: Policy{MaxAttempts: 3, InitialDelay: time.Second}, wantCalls: 1},
		{name: "succeeds on third try", policy: Policy{MaxAttempts: 3, InitialDelay: time.Nanosecond}, wantCalls: 3, wantElapsed: 3, failures: 2},
		{name: "gives up after MaxAttempts", policy: Policy{MaxAttempts: 1, InitialDelay: time.Second}, wantCalls: 1, failures: 1, wantErr: true},
		{name: "MaxDelay capping wait", policy: Policy{MaxAttempts: 2, MaxDelay: time.Second, InitialDelay: time.Second * 2}, wantElapsed: time.Second, wantCalls: 2, failures: 2, wantErr: true},
		{name: "MaxAttempts 0 = 1", policy: Policy{MaxAttempts: 0, InitialDelay: time.Second}, wantCalls: 1, wantErr: true, failures: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				op := func(ctx context.Context) error {
					calls++
					if calls <= tt.failures {
						return errBoom
					}
					return nil
				}

				start := time.Now()
				err := Do(t.Context(), tt.policy, op)
				elapsed := time.Since(start) // exact on synctest's fake clock

				if (err != nil) != tt.wantErr {
					t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
				}
				if calls != tt.wantCalls {
					t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
				}
				if elapsed != tt.wantElapsed {
					t.Errorf("elapsed = %v, want %v", elapsed, tt.wantElapsed)
				}
			})
		})
	}
}
