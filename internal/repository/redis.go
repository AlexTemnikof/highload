package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"high-load/internal/domain"

	"github.com/go-redis/redis/v8"
)

type MetricRepository interface {
	Save(ctx context.Context, metric domain.Metric) error
	Ping(ctx context.Context) error
}

type redisMetricRepository struct {
	client *redis.Client
}

func NewRedisMetricRepository(client *redis.Client) MetricRepository {
	return &redisMetricRepository{client: client}
}

func (r *redisMetricRepository) Save(ctx context.Context, metric domain.Metric) error {
	data, err := json.Marshal(metric)
	if err != nil {
		return fmt.Errorf("marshal metric: %w", err)
	}
	key := fmt.Sprintf("metric:%s:%d", metric.DeviceID, metric.Timestamp)
	return r.client.Set(ctx, key, data, 10*time.Minute).Err()
}

func (r *redisMetricRepository) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}
