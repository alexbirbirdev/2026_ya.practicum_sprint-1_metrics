package postgres

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/stretchr/testify/require"
)

func TestWithRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var attempts []time.Duration
		failure := fmt.Errorf("query: %w", &pq.Error{Code: pqerror.ConnectionFailure})
		err := WithRetry(t.Context(), func() error {
			attempts = append(attempts, time.Since(start))
			return failure
		})
		require.ErrorIs(t, err, failure)
		require.Equal(t, []time.Duration{0, time.Second, 4 * time.Second, 9 * time.Second}, attempts)
	})
}

func TestWithRetryStopsOnUniqueViolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attempts := 0
		conflict := &pq.Error{Code: pqerror.UniqueViolation}
		err := WithRetry(t.Context(), func() error {
			attempts++
			if attempts == 1 {
				return &pq.Error{Code: pqerror.ProtocolViolation}
			}
			return conflict
		})
		require.ErrorIs(t, err, conflict)
		require.Equal(t, 2, attempts)
	})
}

func TestWithRetryCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		start := time.Now()
		err := WithRetry(ctx, func() error {
			return &pq.Error{Code: pqerror.ConnectionException}
		})
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Equal(t, 500*time.Millisecond, time.Since(start))
	})
}
