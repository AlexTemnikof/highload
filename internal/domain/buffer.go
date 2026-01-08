package domain

import (
	"sync"
)

// MetricBuffer defines the interface for storing and retrieving time-series metrics
type MetricBuffer interface {
	Add(deviceID string, value float64)
	Window(deviceID string) []float64
}

type memoryMetricsBuffer struct {
	mu       sync.RWMutex
	values   map[string][]float64
	window   int
	capacity int
}

func NewMetricsBuffer(window, capacity int) MetricBuffer {
	return &memoryMetricsBuffer{
		values:   make(map[string][]float64),
		window:   window,
		capacity: capacity,
	}
}

func (b *memoryMetricsBuffer) Add(deviceID string, value float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	buf := append(b.values[deviceID], value)
	if len(buf) > b.capacity {
		buf = buf[len(buf)-b.capacity:]
	}
	b.values[deviceID] = buf
}

func (b *memoryMetricsBuffer) Window(deviceID string) []float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	values, ok := b.values[deviceID]
	if !ok {
		return nil
	}

	if len(values) <= b.window {
		return values
	}
	return values[len(values)-b.window:]
}
