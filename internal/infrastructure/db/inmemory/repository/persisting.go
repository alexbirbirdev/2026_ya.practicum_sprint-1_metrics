package repository

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	interfaces "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	filestorage "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/file_storage"
)

var _ interfaces.MetricsRepository = (*PersistingMetricsRepository)(nil)

type PersistingMetricsRepository struct {
	mu        sync.Mutex
	innerRepo *MetricsRepository
	storage   filestorage.FileStorage
	interval  time.Duration
}

func NewPersistingMetricsRepository(
	innerRepo *MetricsRepository,
	storage filestorage.FileStorage,
	interval time.Duration,
) *PersistingMetricsRepository {
	return &PersistingMetricsRepository{
		innerRepo: innerRepo,
		storage:   storage,
		interval:  interval,
	}
}

func (p *PersistingMetricsRepository) saveAllMetrics() error {
	entities, err := p.innerRepo.ListMetrics()
	if err != nil {
		return err
	}
	dtos := make([]dto.Metrics, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, entity.MapToDTO())
	}
	return p.storage.Save(dtos)
}

func (p *PersistingMetricsRepository) syncSaveAllMetricsIfNeeded() {
	if p.interval != 0 {
		return
	}

	if err := p.saveAllMetrics(); err != nil {
		log.Printf("failed to save all metrics: %v", err)
	}
}

func (p *PersistingMetricsRepository) RunPeriodicMetricsSaving() {
	if p.interval <= 0 {
		return
	}

	go func() {
		for {
			p.mu.Lock()
			if err := p.saveAllMetrics(); err != nil {
				log.Printf("failed to save all metrics periodically: %v", err)
			}
			p.mu.Unlock()

			time.Sleep(p.interval)
		}
	}()
}

func (p *PersistingMetricsRepository) SaveMetric(metric entity.Metric) (entity.Metric, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	saved, err := p.innerRepo.SaveMetric(metric)
	if err != nil {
		return entity.Metric{}, err
	}

	p.syncSaveAllMetricsIfNeeded()
	return saved, nil
}

func (p *PersistingMetricsRepository) SaveMetrics(ctx context.Context, metrics []entity.Metric) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.innerRepo.SaveMetrics(ctx, metrics); err != nil {
		return err
	}
	p.syncSaveAllMetricsIfNeeded()
	return nil
}

func (p *PersistingMetricsRepository) ListMetrics() ([]entity.Metric, error) {
	return p.innerRepo.ListMetrics()
}

func (p *PersistingMetricsRepository) FindMetricByNameAndType(
	metricName string,
	metricType vo.MetricType,
) (entity.Metric, error) {
	return p.innerRepo.FindMetricByNameAndType(metricName, metricType)
}
