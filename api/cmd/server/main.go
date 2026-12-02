package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"gapwise/api/internal/concept"
	"gapwise/api/internal/db"
	"gapwise/api/internal/httpapi"
)

func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	// Connect to PostgreSQL database
	dbURL := db.DefaultURL()
	sqlDB, err := db.Open(dbURL)
	var conceptRepo concept.Repository
	if err != nil {
		log.Printf("warning: could not connect to PostgreSQL (%v); concept routes will return 503 until database is available", err)
	} else {
		defer sqlDB.Close()
		conceptRepo = concept.NewRepository(sqlDB)
		log.Println("PostgreSQL connection initialized for Concept API")
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapi.NewHandler(allowedOrigin, conceptRepo),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Gapwise API listening on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("API server failed: %v", err)
	}
}
