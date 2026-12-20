package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	interfaces "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	appErrors "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object/errors"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/retry"
)

var _ interfaces.MetricsRepository = (*MetricsRepository)(nil)

type MetricsRepository struct {
	db *sql.DB
}

func NewMetricsRepository(db *sql.DB) *MetricsRepository {
	return &MetricsRepository{db: db}
}

const upsertMetric = `
		INSERT INTO metrics (name, type, delta, value)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (name, type) DO UPDATE SET
			delta = metrics.delta + EXCLUDED.delta,
			value = EXCLUDED.value`

func (r *MetricsRepository) SaveMetric(metric entity.Metric) (entity.Metric, error) {
	const query = upsertMetric + " RETURNING name, type, delta, value"

	var saved entity.Metric
	err := retry.Do(context.Background(), isTransactionRollback, func() error {
		var err error
		saved, err = scanMetric(r.db.QueryRow(query, metric.Name, metric.Type, metric.CounterValue, metric.GaugeValue))
		return err
	})
	return saved, err
}

func (r *MetricsRepository) SaveMetrics(ctx context.Context, metrics []entity.Metric) error {
	return retry.Do(ctx, isTransactionRollback, func() error {
		return r.saveMetrics(ctx, metrics)
	})
}

func (r *MetricsRepository) saveMetrics(ctx context.Context, metrics []entity.Metric) error {
	ordered := slices.Clone(metrics)
	slices.SortStableFunc(ordered, func(a, b entity.Metric) int {
		if order := strings.Compare(a.Name, b.Name); order != 0 {
			return order
		}
		return strings.Compare(a.Type, b.Type)
	})

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, upsertMetric)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, metric := range ordered {
		if _, err := stmt.ExecContext(ctx, metric.Name, metric.Type, metric.CounterValue, metric.GaugeValue); err != nil {
			return err
		}
	}
	return classifyCommitError(tx.Commit())
}

func classifyCommitError(err error) error {
	if err == nil || isTransactionRollback(err) {
		return err
	}
	return fmt.Errorf("%w: %w", appErrors.ErrCommitOutcomeUnknown, err)
}

func (r *MetricsRepository) ListMetrics() ([]entity.Metric, error) {
	var metrics []entity.Metric
	err := WithRetry(context.Background(), func() error {
		var err error
		metrics, err = r.listMetrics()
		return err
	})
	return metrics, err
}

func (r *MetricsRepository) listMetrics() ([]entity.Metric, error) {
	rows, err := r.db.Query("SELECT name, type, delta, value FROM metrics ORDER BY name, type")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []entity.Metric
	for rows.Next() {
		metric, err := scanMetric(rows)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, metric)
	}
	return metrics, rows.Err()
}

func (r *MetricsRepository) FindMetricByNameAndType(name string, metricType vo.MetricType) (entity.Metric, error) {
	const query = "SELECT name, type, delta, value FROM metrics WHERE name = $1 AND type = $2"

	metric, err := r.queryMetric(query, name, metricType.String())
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Metric{}, appErrors.ErrNotFound
	}
	return metric, err
}

func (r *MetricsRepository) queryMetric(query string, args ...any) (entity.Metric, error) {
	var metric entity.Metric
	err := WithRetry(context.Background(), func() error {
		var err error
		metric, err = scanMetric(r.db.QueryRow(query, args...))
		return err
	})
	return metric, err
}

func scanMetric(row interface{ Scan(...any) error }) (entity.Metric, error) {
	var metric entity.Metric
	err := row.Scan(&metric.Name, &metric.Type, &metric.CounterValue, &metric.GaugeValue)
	return metric, err
}
