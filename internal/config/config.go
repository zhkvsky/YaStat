// Package config provides configuration loading and validation from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

const defaultBackfillDays = 7

// Config holds all application configuration parameters.
type Config struct {
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	YandexToken  string
	YandexOrgID  string
	BackfillDays int
}

// Load reads configuration from .env file (if present) and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:         getEnv("PORT", "8080"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "admin"),
		DBPassword:   getEnv("DB_PASSWORD", "admin123"),
		DBName:       getEnv("DB_NAME", "yastat"),
		YandexToken:  os.Getenv("YANDEX_TOKEN"),
		YandexOrgID:  os.Getenv("YANDEX_ORG_ID"),
		BackfillDays: getEnvInt("BACKFILL_DAYS", defaultBackfillDays),
	}

	if cfg.YandexToken == "" {
		return nil, errors.New("YANDEX_TOKEN environment variable is required")
	}

	return cfg, nil
}

// DBDSN builds a PostgreSQL connection string from the configuration.
func (c *Config) DBDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(val)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
