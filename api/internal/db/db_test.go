package db

import (
	"testing"
)

func TestDefaultURL(t *testing.T) {
	// 1. When DATABASE_URL is set, it takes precedence
	t.Run("explicit DATABASE_URL", func(t *testing.T) {
		const customURL = "postgres://custom:pass@remote:5432/custom_db?sslmode=disable"
		t.Setenv("DATABASE_URL", customURL)

		if got := DefaultURL(); got != customURL {
			t.Fatalf("expected %q, got %q", customURL, got)
		}
	})

	// 2. Fallback when DATABASE_URL is unset
	t.Run("fallback with default port 5433", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		t.Setenv("POSTGRES_PORT", "")
		t.Setenv("POSTGRES_USER", "")
		t.Setenv("POSTGRES_PASSWORD", "")
		t.Setenv("POSTGRES_DB", "")

		expected := "postgres://learning_gap_dev:change-me-local-only@localhost:5433/learning_gap_dev?sslmode=disable"
		if got := DefaultURL(); got != expected {
			t.Fatalf("expected %q, got %q", expected, got)
		}
	})

	// 3. Fallback respecting POSTGRES_PORT
	t.Run("fallback with custom port", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		t.Setenv("POSTGRES_PORT", "5434")

		expected := "postgres://learning_gap_dev:change-me-local-only@localhost:5434/learning_gap_dev?sslmode=disable"
		if got := DefaultURL(); got != expected {
			t.Fatalf("expected %q, got %q", expected, got)
		}
	})
}
