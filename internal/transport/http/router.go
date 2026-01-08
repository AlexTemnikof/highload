package http

import (
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(h *Handler) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/api/metrics", h.Metrics).Methods("POST")
	r.HandleFunc("/api/analyze", h.Analyze).Methods("GET")
	r.HandleFunc("/api/anomalies", h.Anomalies).Methods("GET")
	r.HandleFunc("/health", h.Health).Methods("GET")
	r.Handle("/metrics", promhttp.Handler())

	return r
}
