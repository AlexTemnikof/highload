package http

import (
	"encoding/json"
	nethttp "net/http"
	"time"

	"high-load/internal/domain"
	"high-load/internal/observability"
	"high-load/internal/service"
)

type Handler struct {
	Svc service.MetricsService
}

func (h *Handler) Metrics(w nethttp.ResponseWriter, r *nethttp.Request) {
	timer := observability.ObserveRequest("/api/metrics")
	defer timer.ObserveDuration()

	var metric domain.Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		nethttp.Error(w, "invalid json", 400)
		return
	}

	if metric.DeviceID == "" {
		nethttp.Error(w, "device_id is required", 400)
		return
	}

	h.Svc.ProcessMetric(r.Context(), metric)
	respondAccepted(w)
}

func (h *Handler) Analyze(w nethttp.ResponseWriter, r *nethttp.Request) {
	timer := observability.ObserveRequest("/api/analyze")
	defer timer.ObserveDuration()

	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		nethttp.Error(w, "device_id is required", 400)
		return
	}

	respondJSON(w, map[string]interface{}{
		"device_id":       deviceID,
		"rolling_average": h.Svc.GetWindow(deviceID),
		"window_size":     50,
	})
}

func (h *Handler) Anomalies(w nethttp.ResponseWriter, _ *nethttp.Request) {
	observability.RequestsTotal.WithLabelValues("/api/anomalies").Inc()

	var result []domain.AnalyticsResult
	timeout := time.After(100 * time.Millisecond)

	for {
		select {
		case a := <-h.Svc.Anomalies():
			result = append(result, a)
		case <-timeout:
			respondJSON(w, map[string]interface{}{
				"count":     len(result),
				"anomalies": result,
			})
			return
		}
	}
}

func (h *Handler) Health(w nethttp.ResponseWriter, r *nethttp.Request) {
	status := "healthy"
	redis := "connected"

	if !h.Svc.IsHealthy(r.Context()) {
		status = "degraded"
		redis = "disconnected"
	}

	respondJSON(w, map[string]interface{}{
		"status": status,
		"redis":  redis,
		"time":   time.Now().Unix(),
	})
}
