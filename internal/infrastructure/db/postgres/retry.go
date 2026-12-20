package postgres

import (
	"context"
	"errors"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/retry"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

func WithRetry(ctx context.Context, operation func() error) error {
	return retry.Do(ctx, isConnectionError, operation)
}

func isConnectionError(err error) bool {
	var pgErr *pq.Error
	return errors.As(err, &pgErr) && len(pgErr.Code) == 5 && pgErr.Code.Class() == pqerror.ClassConnectionException
}

func isTransactionRollback(err error) bool {
	var pgErr *pq.Error
	return errors.As(err, &pgErr) &&
		(pgErr.Code == pqerror.TRSerializationFailure || pgErr.Code == pqerror.TRDeadlockDetected)
}
