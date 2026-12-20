package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"

	config "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/config/server"
	http "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/logger"

	usecase "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/server"
	metricHandlers "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/metric"
	serverHandler "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/server"
	filestorage "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/file_storage"
	models "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/models/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/repository"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/postgres"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/migrations"
)

func main() {
	logger.InitAppLogger("info")
	if err := run(config.GetConfig()); err != nil {
		log.Fatal(err)
	}
}

func run(cfg config.Server) error {
	var db *sql.DB
	var metricsRepository usecase.MetricsRepository

	if cfg.DB.DSN != "" {
		var err error
		db, err = sql.Open("postgres", cfg.DB.DSN)
		if err != nil {
			return fmt.Errorf("open PostgreSQL: %w", err)
		}
		defer db.Close()

		if err := postgres.WithRetry(context.Background(), func() error {
			return migrations.Up(db)
		}); err != nil {
			return fmt.Errorf("apply PostgreSQL migrations: %w", err)
		}
		metricsRepository = postgres.NewMetricsRepository(db)
	} else {
		var err error
		metricsRepository, err = newLocalRepository(cfg.FileStorage)
		if err != nil {
			return err
		}
	}

	metricsUsecases := usecase.NewMetricUsecases(metricsRepository)
	serverUsecases := server.NewServerUsecase(db)
	router := http.NewHTTPRouter(http.HTTPHandlers{
		Metrics: metricHandlers.NewMetricHandler(metricsUsecases),
		Server:  serverHandler.NewServerHandler(serverUsecases),
	})

	return http.NewHTTPServer(cfg.HTTP.Addr, router)
}

func newLocalRepository(cfg config.FileStorage) (usecase.MetricsRepository, error) {
	inMemoryDB, err := models.NewInMemoryMetrics()
	if err != nil {
		return nil, fmt.Errorf("initialize memory storage: %w", err)
	}

	baseRepository := repository.NewMetricsRepository(inMemoryDB)
	if cfg.FileStoragePath == "" {
		return baseRepository, nil
	}

	fileStorage := filestorage.FileStorage{Path: cfg.FileStoragePath}
	if cfg.Restore {
		loaded, err := fileStorage.Load()
		if err != nil {
			return nil, fmt.Errorf("load metrics from file: %w", err)
		}
		baseRepository.ReplaceAllMetrics(loaded)
	}

	persistingRepository := repository.NewPersistingMetricsRepository(
		baseRepository,
		fileStorage,
		cfg.StoreInterval,
	)
	persistingRepository.RunPeriodicMetricsSaving()
	return persistingRepository, nil
}
