package infra

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"

	_ "modernc.org/sqlite"
)

//go:embed schema/migrations.sql
var migrationSQL string

var _ usecase.TransactionRepository = (*SQLiteRepository)(nil)

// SQLiteRepository is a SQLite-backed implementation of usecase.TransactionRepository.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository opens a SQLite database and runs migrations.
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

// Save persists a TransactionRecord. Validates before inserting.
func (r *SQLiteRepository) Save(ctx context.Context, tx entity.TransactionRecord) error {
	if err := tx.Validate(); err != nil {
		return fmt.Errorf("validate transaction: %w", err)
	}

	const query = `INSERT INTO transactions (id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query, tx.ID, tx.MaskedPAN, tx.Amount, tx.Currency, tx.AuthResult, tx.AuthCode, tx.ErrorDetail, tx.Timestamp)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}
	return nil
}

// FindByID retrieves a TransactionRecord by ID.
func (r *SQLiteRepository) FindByID(ctx context.Context, id string) (entity.TransactionRecord, error) {
	const query = `SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp FROM transactions WHERE id = ?`

	var rec entity.TransactionRecord
	err := r.db.QueryRowContext(ctx, query, id).Scan(&rec.ID, &rec.MaskedPAN, &rec.Amount, &rec.Currency, &rec.AuthResult, &rec.AuthCode, &rec.ErrorDetail, &rec.Timestamp)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.TransactionRecord{}, sharederrors.ErrNotFound
		}
		return entity.TransactionRecord{}, fmt.Errorf("query transaction: %w", err)
	}
	return rec, nil
}

// List retrieves all transactions ordered by timestamp DESC.
func (r *SQLiteRepository) List(ctx context.Context) ([]entity.TransactionRecord, error) {
	const query = `SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp FROM transactions ORDER BY timestamp DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	var records []entity.TransactionRecord
	for rows.Next() {
		var rec entity.TransactionRecord
		if err := rows.Scan(&rec.ID, &rec.MaskedPAN, &rec.Amount, &rec.Currency, &rec.AuthResult, &rec.AuthCode, &rec.ErrorDetail, &rec.Timestamp); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

// Close closes the database connection.
func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
