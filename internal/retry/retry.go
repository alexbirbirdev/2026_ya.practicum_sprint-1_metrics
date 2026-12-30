package retry

import (
	"context"
	"time"
)

func Do(ctx context.Context, retryable func(error) bool, operation func() error) error {
	delays := [...]time.Duration{time.Second, 3 * time.Second, 5 * time.Second}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := operation()
		if err == nil || attempt == len(delays) || !retryable(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delays[attempt]):
		}
	}
}
