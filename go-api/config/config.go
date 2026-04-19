package config

import (
	"os"
)

type Config struct {
	ServerPort     string
	JWTSecret      string
	DatabaseURL    string
	RedisURL       string
}

func LoadConfig() *Config {
	return &Config{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@db:5432/gotest?sslmode=disable"),
		RedisURL:       getEnv("REDIS_URL", "redis://redis:6379"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
