package ports

import (
	"context"
	"time"
)

// TransactionRecord represents a persisted transaction with all audit data.
type TransactionRecord struct {
	ID          string
	MaskedPAN   string
	Amount      float64
	Currency    string
	AuthResult  string
	AuthCode    string
	ErrorDetail string
	Timestamp   time.Time
}

// TransactionWriter persists transaction records.
type TransactionWriter interface {
	// Save persists a transaction record to storage.
	Save(ctx context.Context, tx TransactionRecord) error
}

// TransactionReader retrieves transaction records from storage.
type TransactionReader interface {
	// FindByID retrieves a transaction by its unique identifier.
	FindByID(ctx context.Context, id string) (TransactionRecord, error)

	// List retrieves all transactions ordered by timestamp descending.
	List(ctx context.Context) ([]TransactionRecord, error)
}

// TransactionRepository combines read and write operations on transactions.
// This follows the Interface Segregation Principle: consumers that only need
// to read or write can depend on the smaller interface.
type TransactionRepository interface {
	TransactionWriter
	TransactionReader
}
