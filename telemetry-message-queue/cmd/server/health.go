package main

import "net/http"

func registerHealthRoutes(mux *http.ServeMux) {
	live := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
	mux.HandleFunc("/health/live", live)
	mux.HandleFunc("/healthz", live)

	ready := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
	mux.HandleFunc("/health/ready", ready)
	mux.HandleFunc("/readyz", ready)
}
