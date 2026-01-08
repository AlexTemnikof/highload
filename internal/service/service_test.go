package service

import (
	"context"
	"testing"

	"high-load/internal/domain"
)

type mockRepo struct{}

func (m *mockRepo) Save(ctx context.Context, metric domain.Metric) error { return nil }
func (m *mockRepo) Ping(ctx context.Context) error                       { return nil }

func TestService_ProcessMetric(t *testing.T) {
	buffer := domain.NewMetricsBuffer(2, 5)
	repo := &mockRepo{}
	svc := New(repo, buffer)

	metric := domain.Metric{
		DeviceID:  "test-device",
		CPU:       0.5,
		Timestamp: 123456789,
	}

	svc.ProcessMetric(context.Background(), metric)

	window := svc.GetWindow("test-device")
	if len(window) != 1 {
		t.Errorf("expected window size 1, got %d", len(window))
	}

	if window[0] != 0.5 {
		t.Errorf("expected value 0.5, got %f", window[0])
	}
}
