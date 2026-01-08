package service

import (
	"context"
	"log/slog"
	"math"

	"high-load/internal/domain"
	"high-load/internal/mathutil"
	"high-load/internal/observability"
)

func (s *service) ProcessMetric(ctx context.Context, metric domain.Metric) {
	s.buffer.Add(metric.DeviceID, metric.CPU)

	observability.MetricsProcessed.Inc()
	observability.CurrentRPS.Set(metric.RPS)

	// Async tasks with proper context handling could be better,
	// but for now we keep the goroutines for performance,
	// adding logging and error handling.
	go func() {
		if err := s.repo.Save(ctx, metric); err != nil {
			slog.Error("failed to cache metric", "error", err, "device_id", metric.DeviceID)
		}
	}()

	go s.analyze(metric)
}

func (s *service) analyze(metric domain.Metric) {
	values := s.buffer.Window(metric.DeviceID)
	if len(values) == 0 {
		return
	}

	avg := mathutil.Average(values)
	std := mathutil.StdDev(values, avg)

	var z float64
	if std > 0 {
		z = (metric.CPU - avg) / std
	}

	isAnomaly := math.Abs(z) > 2
	if isAnomaly {
		observability.AnomaliesDetected.Inc()
		slog.Warn("anomaly detected",
			"device_id", metric.DeviceID,
			"value", metric.CPU,
			"z_score", z)
	}

	select {
	case s.anomalies <- domain.AnalyticsResult{
		DeviceID:       metric.DeviceID,
		RollingAverage: avg,
		ZScore:         z,
		IsAnomaly:      isAnomaly,
		Timestamp:      metric.Timestamp,
		Value:          metric.CPU,
	}:
	default:
		slog.Debug("anomalies channel full, dropping result")
	}
}
