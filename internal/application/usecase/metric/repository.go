package metric

import (
	"context"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
)

type MetricsRepository interface {
	SaveMetrics(ctx context.Context, metrics []entity.Metric) error
	SaveMetric(entity.Metric) (entity.Metric, error)
	ListMetrics() ([]entity.Metric, error)
	FindMetricByNameAndType(metricName string, metricType vo.MetricType) (entity.Metric, error)
}
