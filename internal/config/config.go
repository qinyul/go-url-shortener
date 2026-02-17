package config

import (
	"log"
	"os"
)

type Config struct {
	AppHost    string
	AppPort    string
	DBConnStr  string
	RedisAddr  string
	ServerPort string
}

func NewConfig() *Config {
	return &Config{
		AppHost:    getEnv("APP_HOST", "localhost:8080"),
		AppPort:    getEnv("APP_HOST", ":8080"),
		DBConnStr:  mustGetEnv("DATABASE_URL"),
		RedisAddr:  getEnv("REDIS_ADDR", "localhost:6379"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func mustGetEnv(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		log.Fatalf("Missing required environment variable: %s", key)
	}

	return value
}
