package repository

import (
	"context"
	"sync"

	interfaces "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object/errors"
	models "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/models/metric"
)

var _ interfaces.MetricsRepository = (*MetricsRepository)(nil)

type MetricsRepository struct {
	mu sync.Mutex
	db *models.InMemoryMetrics
}

func NewMetricsRepository(
	db *models.InMemoryMetrics,
) *MetricsRepository {
	return &MetricsRepository{
		db: db,
	}
}

func (r *MetricsRepository) ReplaceAllMetrics(metrics []entity.Metric) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.db.Metrics = make([]models.Metric, 0, len(metrics))
	for i := range metrics {
		r.db.Metrics = append(r.db.Metrics, *models.MapToModel(&metrics[i]))
	}
}

func (r *MetricsRepository) SaveMetric(metric entity.Metric) (entity.Metric, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.saveMetricLocked(metric), nil
}

func (r *MetricsRepository) SaveMetrics(ctx context.Context, metrics []entity.Metric) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, metric := range metrics {
		r.saveMetricLocked(metric)
	}
	return nil
}

func (r *MetricsRepository) saveMetricLocked(metric entity.Metric) entity.Metric {
	for i, inMemoryMetric := range r.db.Metrics {
		if inMemoryMetric.ID == metric.Name && inMemoryMetric.MType == metric.Type {
			if metric.CounterValue != nil {
				value := *inMemoryMetric.Delta + *metric.CounterValue
				metric.CounterValue = &value
			}
			r.db.Metrics[i] = *models.MapToModel(&metric)
			return metric
		}
	}

	r.db.Metrics = append(r.db.Metrics, *models.MapToModel(&metric))
	return metric
}

func (r *MetricsRepository) ListMetrics() ([]entity.Metric, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var list []entity.Metric

	for _, metricModel := range r.db.Metrics {
		list = append(list, *metricModel.MapToEntity())
	}

	return list, nil
}

func (r *MetricsRepository) FindMetricByNameAndType(
	metricName string,
	metricType vo.MetricType,
) (entity.Metric, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	response := entity.Metric{}
	for _, inMemoryMetric := range r.db.Metrics {
		if inMemoryMetric.ID == metricName && vo.MetricType(inMemoryMetric.MType) == metricType {
			response = *inMemoryMetric.MapToEntity()
			return response, nil
		}
	}
	return response, errors.ErrNotFound
}
