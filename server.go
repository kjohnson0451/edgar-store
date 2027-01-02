package main

import (
	"encoding/json"
	"net/http"
)

// newHandler builds the whole HTTP surface of edgar-store.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	// Reports only that the process is up. edgar-api calls it for its own
	// /readyz.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/", notFound)
	return mux
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}

func writeJSON(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// A failure here means the client is gone, so there's no one to tell.
	_ = json.NewEncoder(w).Encode(body)
}
