package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/migrations"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestSaveMetricsConcurrentReversedKeys(t *testing.T) {
	dsn := os.Getenv("METRICS_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set METRICS_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	schema := pq.QuoteIdentifier(fmt.Sprintf("metrics_test_%d", time.Now().UnixNano()))
	_, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := db.ExecContext(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE")
		require.NoError(t, err)
	}()

	worker, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer worker.Close()
	worker.SetMaxOpenConns(1)
	_, err = worker.ExecContext(ctx, "SET search_path TO "+schema)
	require.NoError(t, err)
	require.NoError(t, migrations.Up(worker))
	repo := NewMetricsRepository(worker)

	first, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer first.Rollback()
	_, err = first.ExecContext(ctx, "SET LOCAL search_path TO "+schema)
	require.NoError(t, err)
	var firstPID int
	require.NoError(t, first.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&firstPID))
	_, err = first.ExecContext(ctx, upsertMetric, "a", "counter", 1, nil)
	require.NoError(t, err)

	delta, earlier, later := int64(2), 3.0, 4.0
	reversed := []entity.Metric{
		{Name: "b", Type: "gauge", GaugeValue: &earlier},
		{Name: "a", Type: "counter", CounterValue: &delta},
		{Name: "b", Type: "gauge", GaugeValue: &later},
	}
	result := make(chan error, 1)
	go func() {
		defer close(result)
		result <- repo.saveMetrics(ctx, reversed)
	}()
	defer func() {
		cancel()
		_ = first.Rollback()
		for range result {
		}
	}()

	require.Eventually(t, func() bool {
		var blocked bool
		err := db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid))
			)`, firstPID).Scan(&blocked)
		return err == nil && blocked
	}, 5*time.Second, 10*time.Millisecond)
	_, err = first.ExecContext(ctx, upsertMetric, "b", "gauge", nil, 1)
	require.NoError(t, err)
	require.NoError(t, first.Commit())
	require.NoError(t, <-result)

	counter, err := repo.FindMetricByNameAndType("a", vo.CounterMetricType)
	require.NoError(t, err)
	require.Equal(t, int64(3), *counter.CounterValue)
	gauge, err := repo.FindMetricByNameAndType("b", vo.GaugeMetricType)
	require.NoError(t, err)
	require.Equal(t, later, *gauge.GaugeValue)
	require.Equal(t, "b", reversed[0].Name)
}
