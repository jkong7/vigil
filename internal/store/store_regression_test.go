package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestOpenMigrationFailureReturnsNoStore(t *testing.T) {
	url := os.Getenv("VIGIL_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("VIGIL_TEST_DATABASE_URL not set")
	}
	t.Setenv("PGOPTIONS", "-c default_transaction_read_only=on")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s, err := Open(ctx, url)
	if s != nil {
		defer s.Close()
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "25006" {
		t.Fatalf("Open error = %v, want a read-only migration failure", err)
	}
	if s != nil {
		t.Fatal("Open returned a live store after its migration failed")
	}
}
