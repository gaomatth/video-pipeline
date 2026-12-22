package retry

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func main() {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				Do(ctx, Policy{}, func(ctx context.Context) error {

				})
				elapsed := time.Since(start) // exact, on the fake clock
				// TODO: compare calls, err and elapsed
			})
		})
	}
}
