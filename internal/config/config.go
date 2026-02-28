package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBName        string
	DBUser        string
	DBPassword    string
	AppPort       string
	SessionSecret string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DBHost:        getEnv("DB_1_HOST", "localhost"),
		DBPort:        getEnv("DB_1_PORT", "5432"),
		DBName:        getEnv("DB_1_NAME", "koun_dev"),
		DBUser:        getEnv("DB_1_USER", "mario"),
		DBPassword:    getEnv("DB_1_PASSWORD", "mario"),
		AppPort:       getEnv("APP_PORT", "8080"),
		SessionSecret: getEnv("SESSION_SECRET", ""),
	}

	if cfg.SessionSecret == "" {
		return nil, fmt.Errorf("SESSION_SECRET is required")
	}

	return cfg, nil
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
