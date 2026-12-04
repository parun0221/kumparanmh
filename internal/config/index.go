package config

import (
  "os"
  "strconv"
)

type Config struct {
  DatabaseURL          string
  DatabasePoolMax      int
  DatabaseStatementTimeoutMs int
  RedisURL             string
  OpenSearchURL        string
}

func Load() *Config {
  port, _ := strconv.Atoi(os.Getenv("PORT"))
  if port == 0 {
    port = 8080
  }

  return &Config{
    DatabaseURL:          os.Getenv("DATABASE_URL"),
    DatabasePoolMax:      getEnvAsInt("DB_POOL_MAX", 20),
    DatabaseStatementTimeoutMs: getEnvAsInt("DB_STATEMENT_TIMEOUT_MS", 5000),
    RedisURL:             os.Getenv("REDIS_URL"),
    OpenSearchURL:        os.Getenv("OPENSEARCH_URL"),
  }
}

func getEnvAsInt(key string, defaultVal int) int {
  v := os.Getenv(key)
  if v == "" {
    return defaultVal
  }
  n, err := strconv.Atoi(v)
  if err != nil {
    return defaultVal
  }
  return n
}
