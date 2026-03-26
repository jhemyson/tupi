package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
)

var _ usecase.TransactionRepository = (*SQLiteRepository)(nil)

// SQLiteRepository is a SQL-backed implementation of usecase.TransactionRepository.
// It delegates query execution to sqlc-generated Queries and handles
// observability (tracing, metrics) and domain mapping.
type SQLiteRepository struct {
	db      *sql.DB
	queries *Queries
	tracer  observability.Tracer
	metrics observability.RepositoryMetricsRecorder
}

// NewSQLiteRepository creates a repository backed by the given *sql.DB.
// The caller is responsible for opening the connection and running migrations.
func NewSQLiteRepository(db *sql.DB, tracer observability.Tracer, metrics observability.RepositoryMetricsRecorder) *SQLiteRepository {
	return &SQLiteRepository{db: db, queries: New(db), tracer: tracer, metrics: metrics}
}

// Save persists a TransactionRecord. Validates before inserting.
func (r *SQLiteRepository) Save(ctx context.Context, tx entity.TransactionRecord) error {
	ctx, span := r.tracer.StartSpan(ctx, "repository.Save")
	defer span.End()
	start := time.Now()
	outcome := "success"
	defer func() {
		r.metrics.RecordOperation(ctx, "save", outcome, time.Since(start).Seconds())
	}()

	if err := tx.Validate(); err != nil {
		outcome = "error"
		span.SetError(err)
		return fmt.Errorf("validate transaction: %w", err)
	}

	err := r.queries.SaveTransaction(ctx, SaveTransactionParams{
		ID:          tx.ID,
		MaskedPan:   tx.MaskedPAN,
		Amount:      tx.Amount,
		Currency:    tx.Currency,
		AuthResult:  tx.AuthResult,
		AuthCode:    tx.AuthCode,
		ErrorDetail: tx.ErrorDetail,
		Timestamp:   tx.Timestamp,
	})
	if err != nil {
		outcome = "error"
		span.SetError(err)
		return fmt.Errorf("insert transaction: %w", err)
	}
	return nil
}

// FindByID retrieves a TransactionRecord by ID.
func (r *SQLiteRepository) FindByID(ctx context.Context, id string) (entity.TransactionRecord, error) {
	ctx, span := r.tracer.StartSpan(ctx, "repository.FindByID")
	defer span.End()
	start := time.Now()
	outcome := "success"
	defer func() {
		r.metrics.RecordOperation(ctx, "find_by_id", outcome, time.Since(start).Seconds())
	}()

	row, err := r.queries.FindTransactionByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			outcome = "not_found"
			return entity.TransactionRecord{}, sharederrors.ErrNotFound
		}
		outcome = "error"
		span.SetError(err)
		return entity.TransactionRecord{}, fmt.Errorf("query transaction: %w", err)
	}
	return toEntity(row), nil
}

// List retrieves all transactions ordered by timestamp DESC.
func (r *SQLiteRepository) List(ctx context.Context) ([]entity.TransactionRecord, error) {
	ctx, span := r.tracer.StartSpan(ctx, "repository.List")
	defer span.End()
	start := time.Now()
	outcome := "success"
	defer func() {
		r.metrics.RecordOperation(ctx, "list", outcome, time.Since(start).Seconds())
	}()

	rows, err := r.queries.ListTransactions(ctx)
	if err != nil {
		outcome = "error"
		span.SetError(err)
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	records := make([]entity.TransactionRecord, len(rows))
	for i, row := range rows {
		records[i] = toEntity(row)
	}
	return records, nil
}

// Close closes the database connection.
func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

// toEntity maps a sqlc-generated Transaction to the domain entity.
func toEntity(t Transaction) entity.TransactionRecord {
	return entity.TransactionRecord{
		ID:          t.ID,
		MaskedPAN:   t.MaskedPan,
		Amount:      t.Amount,
		Currency:    t.Currency,
		AuthResult:  t.AuthResult,
		AuthCode:    t.AuthCode,
		ErrorDetail: t.ErrorDetail,
		Timestamp:   t.Timestamp,
	}
}
