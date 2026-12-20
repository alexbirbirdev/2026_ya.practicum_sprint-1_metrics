package postgres

import (
	"context"
	"fmt"
	"io"
	"testing"
	"testing/synctest"
	"time"

	appErrors "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object/errors"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/retry"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/stretchr/testify/require"
)

func TestWriteRetryCommitOutcome(t *testing.T) {
	for _, failure := range []error{
		&pq.Error{Code: pqerror.ConnectionFailure},
		&pq.Error{Code: pqerror.TransactionResolutionUnknown},
		io.EOF,
	} {
		attempts := 0
		err := retry.Do(t.Context(), isTransactionRollback, func() error {
			attempts++
			return classifyCommitError(failure)
		})
		require.ErrorIs(t, err, appErrors.ErrCommitOutcomeUnknown)
		require.ErrorIs(t, err, failure)
		require.Equal(t, 1, attempts)
	}

	for _, code := range []pq.ErrorCode{pqerror.TRDeadlockDetected, pqerror.TRSerializationFailure} {
		synctest.Test(t, func(t *testing.T) {
			attempts := 0
			err := retry.Do(t.Context(), isTransactionRollback, func() error {
				attempts++
				if attempts == 1 {
					return classifyCommitError(&pq.Error{Code: code})
				}
				return nil
			})
			require.NoError(t, err)
			require.Equal(t, 2, attempts)
		})
	}
}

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
