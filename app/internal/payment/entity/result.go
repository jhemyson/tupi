package entity

import (
	"fmt"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

// TransactionResult represents the outcome of processing an EMV transaction.
type TransactionResult struct {
	ID        string
	Approved  bool
	Reason    string
	MaskedPAN string
	AuthCode  string
}

// Validate checks that a TransactionResult has valid fields.
func (r *TransactionResult) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("ID is required: %w", sharederrors.ErrValidation)
	}
	if r.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", sharederrors.ErrValidation)
	}
	return nil
}
