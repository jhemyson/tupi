package entity

import (
	"fmt"
	"strings"
	"time"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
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

// Validate checks that a TransactionRecord has valid fields.
// MaskedPAN must contain asterisks to prevent storing full PAN (PCI DSS).
func (t *TransactionRecord) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("ID is required: %w", sharederrors.ErrValidation)
	}
	if t.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", sharederrors.ErrValidation)
	}
	if !strings.Contains(t.MaskedPAN, "*") {
		return fmt.Errorf("MaskedPAN must contain asterisks (got full PAN?): %w", sharederrors.ErrValidation)
	}
	if t.Amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", sharederrors.ErrValidation)
	}
	if t.AuthResult == "" {
		return fmt.Errorf("auth result is required: %w", sharederrors.ErrValidation)
	}
	return nil
}
