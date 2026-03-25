package database

import (
	"testing"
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

	schema := `CREATE TABLE test_items (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL
	);`

	if err := RunMigrations(db, schema); err != nil {
		t.Fatalf("expected no error running migrations, got %v", err)
	}

	// Verify table exists by inserting and querying
	_, err = db.Exec("INSERT INTO test_items (name) VALUES (?)", "hello")
	if err != nil {
		t.Fatalf("expected insert to succeed, got %v", err)
	}

	var name string
	err = db.QueryRow("SELECT name FROM test_items WHERE id = 1").Scan(&name)
	if err != nil {
		t.Fatalf("expected query to succeed, got %v", err)
	}
	if name != "hello" {
		t.Errorf("expected name 'hello', got %q", name)
	}
}

func TestRunMigrationsInvalidSQL(t *testing.T) {
	t.Parallel()

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	err = RunMigrations(db, "INVALID SQL STATEMENT")
	if err == nil {
		t.Fatal("expected error for invalid SQL, got nil")
	}
}
