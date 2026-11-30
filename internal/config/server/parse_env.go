package server

import (
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v6"
)

type envConfig struct {
	Addr          string `env:"ADDRESS"`
	StoreInterval int    `env:"STORE_INTERVAL"`
}

func applyEnv(cfg *Server) {
	if path := os.Getenv("FILE_STORAGE_PATH"); path != "" {
		cfg.FileStorage.FileStoragePath = path
	}
	if dsn := os.Getenv("DATABASE_DSN"); dsn != "" {
		cfg.DB.DSN = dsn
	}

	var e envConfig
	err := env.Parse(&e)
	if err != nil {
		return
	}
	if e.Addr != "" {
		cfg.HTTP.Addr = e.Addr
	}
	if _, ok := os.LookupEnv("STORE_INTERVAL"); ok {
		if e.StoreInterval >= 0 {
			cfg.FileStorage.StoreInterval = time.Duration(e.StoreInterval) * time.Second
		}
	}
	if _, ok := os.LookupEnv("RESTORE"); ok {
		cfg.FileStorage.Restore = parseBool(os.Getenv("RESTORE"))
	}
}

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true":
		return true
	default:
		return false
	}
}
