package config

import (
	"errors"
	"os"
)

const (
	envHTTPAddr    = "HTTP_ADDR"
	envDatabaseURL = "DATABASE_URL"

	defaultHTTPAddr = ":8080"
)

// структура конфига HTTPAddr порт запуска DatabaseURL переменая бд
type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

// создает конфиг для запуска
func Load() (Config, error) {
	httpAddr := os.Getenv(envHTTPAddr)
	if httpAddr == "" {
		httpAddr = defaultHTTPAddr
	}

	databaseURL := os.Getenv(envDatabaseURL)
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	return Config{
		HTTPAddr:    httpAddr,
		DatabaseURL: databaseURL,
	}, nil
}
