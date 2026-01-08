package http

import (
	"encoding/json"
	nethttp "net/http"
)

func respondJSON(w nethttp.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func respondAccepted(w nethttp.ResponseWriter) {
	w.WriteHeader(nethttp.StatusAccepted)
	respondJSON(w, map[string]string{"status": "accepted"})
}
