package main

import (
	"log/slog"
	"net/http"
	"os"

	"high-load/internal/config"
	"high-load/internal/domain"
	"high-load/internal/repository"
	"high-load/internal/service"
	transport "high-load/internal/transport/http"

	"github.com/go-redis/redis/v8"
)

func main() {
	// Initialize structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	// Initialize layers
	repo := repository.NewRedisMetricRepository(redisClient)
	buffer := domain.NewMetricsBuffer(cfg.BufferWindow, cfg.BufferCapacity)
	svc := service.New(repo, buffer)

	handler := &transport.Handler{Svc: svc}
	router := transport.NewRouter(handler)

	slog.Info("Server starting", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
