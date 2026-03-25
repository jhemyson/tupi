// Package storage provides a SQLite-backed implementation of the
// TransactionRepository port.
package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jhemyson/emv-processor/internal/domain"
	"github.com/jhemyson/emv-processor/internal/ports"

	_ "modernc.org/sqlite"
)

//go:embed schema/migrations.sql
var migrationSQL string

// Compile-time check: SQLiteRepository must implement ports.TransactionRepository.
var _ ports.TransactionRepository = (*SQLiteRepository)(nil)

// SQLiteRepository is a SQLite-backed implementation of ports.TransactionRepository.
// It uses modernc.org/sqlite, a pure-Go driver that requires no CGO.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository opens a SQLite database at dbPath and runs the schema
// migration. Use ":memory:" for an in-memory database suitable for tests.
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if _, err := db.Exec(migrationSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return &SQLiteRepository{db: db}, nil
}

// Save persists a TransactionRecord to the database.
// It calls tx.Validate() before inserting to ensure data integrity.
func (r *SQLiteRepository) Save(ctx context.Context, tx ports.TransactionRecord) error {
	if err := tx.Validate(); err != nil {
		return fmt.Errorf("validate transaction: %w", err)
	}

	const query = `
		INSERT INTO transactions (id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		tx.ID,
		tx.MaskedPAN,
		tx.Amount,
		tx.Currency,
		tx.AuthResult,
		tx.AuthCode,
		tx.ErrorDetail,
		tx.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}

	return nil
}

// FindByID retrieves a TransactionRecord by its unique identifier.
// It returns domain.ErrNotFound if no record matches the given id.
func (r *SQLiteRepository) FindByID(ctx context.Context, id string) (ports.TransactionRecord, error) {
	const query = `
		SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp
		FROM transactions
		WHERE id = ?
	`

	var rec ports.TransactionRecord
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rec.ID,
		&rec.MaskedPAN,
		&rec.Amount,
		&rec.Currency,
		&rec.AuthResult,
		&rec.AuthCode,
		&rec.ErrorDetail,
		&rec.Timestamp,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ports.TransactionRecord{}, domain.ErrNotFound
		}
		return ports.TransactionRecord{}, fmt.Errorf("query transaction: %w", err)
	}

	return rec, nil
}

// List retrieves all transaction records ordered by timestamp descending
// (most recent first).
func (r *SQLiteRepository) List(ctx context.Context) ([]ports.TransactionRecord, error) {
	const query = `
		SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp
		FROM transactions
		ORDER BY timestamp DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	var records []ports.TransactionRecord
	for rows.Next() {
		var rec ports.TransactionRecord
		if err := rows.Scan(
			&rec.ID,
			&rec.MaskedPAN,
			&rec.Amount,
			&rec.Currency,
			&rec.AuthResult,
			&rec.AuthCode,
			&rec.ErrorDetail,
			&rec.Timestamp,
		); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}

	return records, nil
}

// Close closes the underlying database connection.
func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
