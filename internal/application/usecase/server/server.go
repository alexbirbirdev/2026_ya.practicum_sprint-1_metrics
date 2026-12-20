package server

import (
	"context"
	"database/sql"
	"time"

	appErrors "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object/errors"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/postgres"
)

type ServerUsecase struct {
	db *sql.DB
}

func NewServerUsecase(db *sql.DB) *ServerUsecase {
	return &ServerUsecase{db: db}
}

func (u *ServerUsecase) Ping() error {
	if u.db == nil {
		return appErrors.ErrDatabaseConnection
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return postgres.WithRetry(ctx, func() error {
		return u.db.PingContext(ctx)
	})
}
