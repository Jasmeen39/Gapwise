package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"gapwise/api/migrations"
)

func main() {
	if len(os.Args) < 2 {
		printUsageAndExit()
	}

	command := os.Args[1]

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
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
		databaseURL = fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", user, password, port, dbName)
		log.Printf("DATABASE_URL not set; defaulting to local development database on port %s", port)
	}

	// Initialize the embedded migrations source driver
	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		log.Fatalf("failed to create migration source driver: %v", err)
	}

	// Open standard database/sql connection using pgx driver
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("failed to open database connection: %v", err)
	}
	defer db.Close()

	// Initialize the database migration driver using pgx v5
	dbDriver, err := pgxmigrate.WithInstance(db, &pgxmigrate.Config{})
	if err != nil {
		log.Fatalf("failed to create pgx migration driver: %v", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "pgx5", dbDriver)
	if err != nil {
		log.Fatalf("failed to initialize migration instance: %v", err)
	}
	defer func() {
		sourceErr, dbErr := m.Close()
		if sourceErr != nil {
			log.Printf("warning: closing migration source driver: %v", sourceErr)
		}
		if dbErr != nil {
			log.Printf("warning: closing migration database driver: %v", dbErr)
		}
	}()

	switch command {
	case "up":
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Println("database schema is already up to date (no migrations applied)")
				return
			}
			log.Fatalf("migration up failed: %v", err)
		}
		log.Println("applied all migrations successfully (up)")

	case "down":
		steps := 1
		if len(os.Args) >= 3 {
			parsedSteps, err := strconv.Atoi(os.Args[2])
			if err != nil || parsedSteps < 1 {
				log.Fatalf("invalid steps argument for down: %q (expected positive integer)", os.Args[2])
			}
			steps = parsedSteps
		}

		if err := m.Steps(-steps); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Println("no migrations to roll back")
				return
			}
			log.Fatalf("migration down failed: %v", err)
		}
		log.Printf("rolled back %d migration(s) successfully (down)\n", steps)

	default:
		printUsageAndExit()
	}
}

func printUsageAndExit() {
	fmt.Fprintf(os.Stderr, "Usage: migrate <command> [arguments]\n\n")
	fmt.Fprintf(os.Stderr, "Supported commands:\n")
	fmt.Fprintf(os.Stderr, "  up       Apply all pending migrations\n")
	fmt.Fprintf(os.Stderr, "  down 1   Roll back the most recent migration (or specify N steps)\n")
	os.Exit(1)
}

