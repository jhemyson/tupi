package database

import (
	"testing"
	"testing/fstest"
)

func TestOpenSQLiteMemory(t *testing.T) {
	t.Parallel()

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("expected ping to succeed, got %v", err)
	}
}

func TestRunMigrations(t *testing.T) {
	t.Parallel()

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	if err := RunMigrations(db); err != nil {
		t.Fatalf("expected no error running migrations, got %v", err)
	}

	_, err = db.Exec(`INSERT INTO transactions (
		id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp
	) VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		"tx-001", "411111******1111", 10000, "BRL", "approved", "AUTH01", "",
	)
	if err != nil {
		t.Fatalf("expected insert to succeed, got %v", err)
	}

	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count)
	if err != nil {
		t.Fatalf("expected query to succeed, got %v", err)
	}
	if count == 0 {
		t.Fatal("expected at least one recorded migration")
	}
}

func TestRunMigrationsIdempotent(t *testing.T) {
	t.Parallel()

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	if err := RunMigrations(db); err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second run failed: %v", err)
	}

	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count)
	if err != nil {
		t.Fatalf("query applied migrations failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 applied migration, got %d", count)
	}
}

func TestRunMigrationsFromFSInvalidSQL(t *testing.T) {
	t.Parallel()

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	err = RunMigrationsFromFS(db, fstest.MapFS{
		"migrations/000001_bad.sql": {Data: []byte("INVALID SQL STATEMENT")},
	}, "migrations")
	if err == nil {
		t.Fatal("expected error for invalid SQL, got nil")
	}
}
