package observability

import "github.com/prometheus/client_golang/prometheus/promauto"
import "github.com/prometheus/client_golang/prometheus"

func ObserveRequest(endpoint string) *prometheus.Timer {
	RequestsTotal.WithLabelValues(endpoint).Inc()
	return prometheus.NewTimer(
		RequestDuration.WithLabelValues(endpoint),
	)
}

var (
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Name: "highload_requests_total"},
		[]string{"endpoint"},
	)

	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Name: "highload_request_duration_seconds"},
		[]string{"endpoint"},
	)

	AnomaliesDetected = promauto.NewCounter(
		prometheus.CounterOpts{Name: "highload_anomalies_detected_total"},
	)

	MetricsProcessed = promauto.NewCounter(
		prometheus.CounterOpts{Name: "highload_metrics_processed_total"},
	)

	CurrentRPS = promauto.NewGauge(
		prometheus.GaugeOpts{Name: "highload_current_rps"},
	)
)
