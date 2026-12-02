package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config holds the parameters for connecting to PostgreSQL.
type Config struct {
	URL string
}

// DefaultURL builds a connection URL from environment variables,
// matching the Gapwise compose.yaml and .env.example defaults (host port 5433).
func DefaultURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5433"
	}
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		user = "learning_gap_dev"
	}
	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		password = "change-me-local-only"
	}
	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "learning_gap_dev"
	}

	return fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", user, password, port, dbName)
}

// Open creates and configures a thread-safe connection pool (*sql.DB) for PostgreSQL.
func Open(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Configure connection pool parameters for reliable performance
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// Verify connectivity with a short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Println("connected to PostgreSQL successfully")
	return db, nil
}
