package httpapi

import (
	"encoding/json"
	"net/http"

	"gapwise/api/internal/concept"
)

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// NewHandler builds the HTTP routes for the API.
// The allowed origin is configurable so local development and deployment can
// use different frontend URLs without changing application code.
func NewHandler(allowedOrigin string, repo ...concept.Repository) http.Handler {
	var conceptRepo concept.Repository
	if len(repo) > 0 {
		conceptRepo = repo[0]
	}
	ch := newConceptHandler(conceptRepo)

	mux := http.NewServeMux()

	// Liveness & health probe
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(healthResponse{
			Status:  "ok",
			Service: "gapwise-api",
		})
	})

	// Concept Management & Graph routes
	mux.HandleFunc("GET /api/concepts", ch.list)
	mux.HandleFunc("GET /api/concepts/{id}", ch.get)
	mux.HandleFunc("POST /api/concepts", ch.create)
	mux.HandleFunc("PUT /api/concepts/{id}", ch.update)
	mux.HandleFunc("DELETE /api/concepts/{id}", ch.delete)
	mux.HandleFunc("GET /api/concepts/{id}/prerequisites", ch.getPrerequisites)
	mux.HandleFunc("GET /api/concepts/{id}/dependents", ch.getDependents)
	mux.HandleFunc("GET /api/graph", ch.getGraph)
	mux.HandleFunc("POST /api/concepts/{id}/prerequisites", ch.addPrerequisite)
	mux.HandleFunc("DELETE /api/concepts/{id}/prerequisites/{prereqId}", ch.removePrerequisite)

	return withCORS(allowedOrigin, mux)
}

func isAllowedOrigin(origin, allowedOrigin string) bool {
	if origin == "" {
		return false
	}
	if origin == allowedOrigin {
		return true
	}
	// For local development convenience, allow both localhost and 127.0.0.1 on port 5173
	// when either loopback address is configured as the allowed origin.
	if (allowedOrigin == "http://localhost:5173" || allowedOrigin == "http://127.0.0.1:5173") &&
		(origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173") {
		return true
	}
	return false
}

func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if isAllowedOrigin(origin, allowedOrigin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			if origin != "" && !isAllowedOrigin(origin, allowedOrigin) {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
