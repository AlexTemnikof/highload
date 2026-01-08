package service

import (
	"context"

	"high-load/internal/domain"
	"high-load/internal/repository"
)

type MetricsService interface {
	ProcessMetric(ctx context.Context, metric domain.Metric)
	GetWindow(deviceID string) []float64
	Anomalies() <-chan domain.AnalyticsResult
	IsHealthy(ctx context.Context) bool
}

type service struct {
	repo      repository.MetricRepository
	buffer    domain.MetricBuffer
	anomalies chan domain.AnalyticsResult
}

func New(repo repository.MetricRepository, buffer domain.MetricBuffer) MetricsService {
	return &service{
		repo:      repo,
		buffer:    buffer,
		anomalies: make(chan domain.AnalyticsResult, 100),
	}
}

func (s *service) GetWindow(deviceID string) []float64 {
	return s.buffer.Window(deviceID)
}

func (s *service) Anomalies() <-chan domain.AnalyticsResult {
	return s.anomalies
}

func (s *service) IsHealthy(ctx context.Context) bool {
	return s.repo.Ping(ctx) == nil
}
