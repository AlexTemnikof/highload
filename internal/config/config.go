package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           string
	RedisAddr      string
	BufferWindow   int
	BufferCapacity int
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		BufferWindow:   getEnvInt("BUFFER_WINDOW", 50),
		BufferCapacity: getEnvInt("BUFFER_CAPACITY", 1000),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
