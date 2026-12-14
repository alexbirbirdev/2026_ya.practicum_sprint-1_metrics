package metric

import (
	"context"
	"errors"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	appErrors "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object/errors"
)

type MetricUsecases struct {
	repo MetricsRepository
}

func NewMetricUsecases(
	repo MetricsRepository,
) *MetricUsecases {
	return &MetricUsecases{
		repo: repo,
	}
}

func (u *MetricUsecases) UpdateMetrics(ctx context.Context, in []dto.Metrics) error {
	metrics := make([]entity.Metric, 0, len(in))
	for _, m := range in {
		if m.ID == "" || m.Validate() != nil {
			return appErrors.ErrHTTPStatusBadRequest
		}
		metrics = append(metrics, entity.Metric{Name: m.ID, Type: m.MType, CounterValue: m.Delta, GaugeValue: m.Value})
	}
	if len(metrics) == 0 {
		return nil
	}
	return u.repo.SaveMetrics(ctx, metrics)
}

func (u *MetricUsecases) IncrementCounter(in dto.Metrics) (dto.Metrics, error) {
	metric, err := entity.NewCounterMetric(in.ID, *in.Delta)
	if err != nil {
		return dto.Metrics{}, err
	}
	saved, err := u.repo.SaveMetric(*metric)
	return saved.MapToDTO(), err
}

func (u *MetricUsecases) UpdateGauge(in dto.Metrics) (dto.Metrics, error) {
	metric, err := entity.NewGaugeMetric(in.ID, *in.Value)
	if err != nil {
		return dto.Metrics{}, err
	}
	saved, err := u.repo.SaveMetric(*metric)
	return saved.MapToDTO(), err
}

func (u *MetricUsecases) GetAllMetrics() ([]dto.Metrics, error) {
	var list []dto.Metrics

	metrics, err := u.repo.ListMetrics()
	if err != nil {
		return []dto.Metrics{}, err
	}
	for _, m := range metrics {
		metric := m.MapToDTO()
		list = append(list, metric)
	}
	return list, nil
}

func (u *MetricUsecases) GetMetricByNameAndType(metricName string, metricType vo.MetricType) (dto.Metrics, error) {
	existMetric, err := u.repo.FindMetricByNameAndType(metricName, vo.MetricType(metricType))
	if err != nil {
		if errors.Is(err, appErrors.ErrNotFound) {
			return dto.Metrics{}, appErrors.ErrNotFound
		}
		return dto.Metrics{}, err
	}

	metric := existMetric.MapToDTO()

	return metric, nil
}
