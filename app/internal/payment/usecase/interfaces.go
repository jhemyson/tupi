// Package usecase defines the application business rules and interface
// contracts for the payment bounded context.
package usecase

import (
	"context"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

// CardReader extracts card data from raw TLV-encoded bytes.
type CardReader interface {
	ReadCard(tlvData []byte) (*entity.CardData, error)
}

// PANValidator validates a Primary Account Number.
type PANValidator interface {
	Validate(ctx context.Context, pan string) error
}

// ExpiryValidator validates a card expiration date.
type ExpiryValidator interface {
	Validate(ctx context.Context, expiryDate time.Time) error
}

// CVMValidator validates Cardholder Verification Method results.
type CVMValidator interface {
	Validate(ctx context.Context, cvmResults [3]byte) error
}

// CardValidator validates all aspects of a card.
type CardValidator interface {
	ValidateCard(ctx context.Context, card *entity.CardData) error
}

// Gateway sends authorization requests to an acquiring network.
type Gateway interface {
	Authorize(ctx context.Context, req entity.AuthRequest) (entity.AuthResponse, error)
}

// TransactionWriter persists transaction records.
type TransactionWriter interface {
	Save(ctx context.Context, tx entity.TransactionRecord) error
}

// TransactionReader retrieves transaction records.
type TransactionReader interface {
	FindByID(ctx context.Context, id string) (entity.TransactionRecord, error)
	List(ctx context.Context) ([]entity.TransactionRecord, error)
}

// TransactionRepository combines read, write, and lifecycle operations.
type TransactionRepository interface {
	TransactionWriter
	TransactionReader
	Close() error
}

// TransactionProcessor orchestrates the full EMV transaction flow.
type TransactionProcessor interface {
	Process(ctx context.Context, tlvData []byte, amount int64, currency string) (*entity.TransactionResult, error)
}
