package agent

import (
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	service "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/service/agent"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	handler "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/agent"
	db "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/models/agent"
)

type AgentUsecase struct {
	Handler handler.Handler
}

func NewAgentUsecase(
	handler handler.Handler,
) *AgentUsecase {
	return &AgentUsecase{
		Handler: handler,
	}
}

func (u *AgentUsecase) CollectMetrics(keys *db.MetricsKeys, values *db.MetricsValues, interval time.Duration) {
	for {
		for _, m := range keys.CounterMetricsKeys {
			if m == "PollCount" {
				values.IncCounter(m)
			}
		}
		for _, m := range keys.GaugeMetricsKeys {
			if m == "RandomValue" {
				values.SetGauge(m, rand.Float64())
			} else {
				values.SetGauge(m, service.GetMetricValue(m))
			}
		}
		time.Sleep(interval)
	}
}

func (u *AgentUsecase) SendMetrics(keys *db.MetricsKeys, values *db.MetricsValues, interval time.Duration) {
	for {
		u.sendBatch(keys, values)
		time.Sleep(interval)
	}
}

func (u *AgentUsecase) sendBatch(keys *db.MetricsKeys, values *db.MetricsValues) {
	counters, gauges := values.Snapshot()
	batch := make([]dto.Metrics, 0, len(counters)+len(gauges))
	for _, name := range keys.CounterMetricsKeys {
		if delta, ok := counters[name]; ok {
			batch = append(batch, dto.Metrics{ID: name, MType: vo.CounterMetricType.String(), Delta: &delta})
		}
	}
	for _, name := range keys.GaugeMetricsKeys {
		if value, ok := gauges[name]; ok {
			batch = append(batch, dto.Metrics{ID: name, MType: vo.GaugeMetricType.String(), Value: &value})
		}
	}
	if len(batch) == 0 {
		return
	}

	status, err := u.Handler.SendMetrics(batch)
	if err == nil && status == http.StatusNotFound {
		for _, metric := range batch {
			status, err := u.Handler.SendMetric(metric)
			if err == nil && status == http.StatusOK && metric.IsCounter() {
				values.SubCounter(metric.ID, *metric.Delta)
			}
		}
		return
	}
	if err != nil || status != http.StatusOK {
		return
	}
	for _, metric := range batch {
		if metric.IsCounter() {
			values.SubCounter(metric.ID, *metric.Delta)
		}
	}
}
