package config

import (
	"os"
	"strconv"
)

type DBConfig struct {
	URL                string
	PoolMax            int
	StatementTimeoutMs int
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		URL:                getEnv("DATABASE_URL", "postgres://article:article@localhost:5432/article?sslmode=disable"),
		PoolMax:            getEnvInt("DB_POOL_MAX", 20),
		StatementTimeoutMs: getEnvInt("DB_STATEMENT_TIMEOUT_MS", 5000),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}
