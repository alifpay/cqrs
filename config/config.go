package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPPort       string
	DatabaseURL    string
	TemporalAddr   string
	TemporalTaskQueue string
}

func Load() Config {
	return Config{
		HTTPPort:          getEnv("HTTP_PORT", "8081"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://cqrs:cqrs@localhost:5432/cqrs?sslmode=disable"),
		TemporalAddr:      getEnv("TEMPORAL_ADDR", "localhost:7233"),
		TemporalTaskQueue: getEnv("TEMPORAL_TASK_QUEUE", "bank-crm"),
	}
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%s", c.HTTPPort)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
