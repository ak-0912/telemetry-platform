package infrastructure

import (
	"net/http"
	"sync/atomic"
)

func registerProbeRoutes(mux *http.ServeMux, ready *atomic.Bool) {
	live := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
	mux.HandleFunc("/health/live", live)
	mux.HandleFunc("/livez", live)

	readyHandler := func(w http.ResponseWriter, _ *http.Request) {
		if !ready.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	}
	mux.HandleFunc("/health/ready", readyHandler)
	mux.HandleFunc("/readyz", readyHandler)
}
