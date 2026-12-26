package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTPConfig     `envPrefix:"HTTP_"`
	Postgres PostgresConfig `envPrefix:"POSTGRES_"`
	Logger   LoggerConfig   `envPrefix:"LOG_"`
}

type HTTPConfig struct {
	Port         int           `env:"PORT" envDefault:"8080"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout  time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
}

type PostgresConfig struct {
	Host     string `env:"HOST" envDefault:"localhost"`
	Port     int    `env:"PORT" envDefault:"5432"`
	User     string `env:"USER,required,notEmpty"`
	Password string `env:"PASSWORD,required,notEmpty"`
	Database string `env:"DB,required,notEmpty"`
	SSLMode  string `env:"SSLMODE" envDefault:"verify-full"`
	MaxConns int32  `env:"MAX_CONNS" envDefault:"10"`
}

type LoggerConfig struct {
	Level slog.Level `env:"LEVEL" envDefault:"info"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return nil, fmt.Errorf("read .env: %w", err)
		}
		return nil, errors.New("invalid .env syntax")
	}

	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c Config) validate() error {
	switch {
	case c.HTTP.Port < 1 || c.HTTP.Port > 65535:
		return errors.New("HTTP_PORT must be between 1 and 65535")
	case c.HTTP.ReadTimeout <= 0:
		return errors.New("HTTP_READ_TIMEOUT must be positive")
	case c.HTTP.WriteTimeout <= 0:
		return errors.New("HTTP_WRITE_TIMEOUT must be positive")
	case c.HTTP.IdleTimeout <= 0:
		return errors.New("HTTP_IDLE_TIMEOUT must be positive")
	case strings.TrimSpace(c.Postgres.Host) == "":
		return errors.New("POSTGRES_HOST must not be blank")
	case c.Postgres.Port < 1 || c.Postgres.Port > 65535:
		return errors.New("POSTGRES_PORT must be between 1 and 65535")
	case strings.TrimSpace(c.Postgres.User) == "":
		return errors.New("POSTGRES_USER must not be blank")
	case strings.TrimSpace(c.Postgres.Password) == "":
		return errors.New("POSTGRES_PASSWORD must not be blank")
	case strings.TrimSpace(c.Postgres.Database) == "":
		return errors.New("POSTGRES_DB must not be blank")
	case c.Postgres.MaxConns <= 0:
		return errors.New("POSTGRES_MAX_CONNS must be positive")
	}

	switch c.Postgres.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return nil
	default:
		return errors.New("invalid POSTGRES_SSLMODE")
	}
}
