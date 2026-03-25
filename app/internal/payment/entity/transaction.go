package entity

import (
	"fmt"
	"time"
)

var validAuthResults = map[string]struct{}{
	"approved":            {},
	"declined":            {},
	"validation_error":    {},
	"communication_error": {},
}

// TransactionRecord represents a persisted transaction with all audit data.
type TransactionRecord struct {
	ID          string
	MaskedPAN   string
	Amount      int64
	Currency    string
	AuthResult  string
	AuthCode    string
	ErrorDetail string
	Timestamp   time.Time
}

// Validate checks that a TransactionRecord has valid fields.
// MaskedPAN must contain asterisks to prevent storing full PAN (PCI DSS).
func (t *TransactionRecord) Validate() error {
	if err := validateRequiredString("ID", t.ID); err != nil {
		return err
	}
	if err := validateMaskedPAN(t.MaskedPAN); err != nil {
		return err
	}
	if err := validateAmount(t.Amount); err != nil {
		return err
	}
	if err := validateCurrency(t.Currency); err != nil {
		return err
	}
	if err := validateRequiredString("auth result", t.AuthResult); err != nil {
		return err
	}
	if _, ok := validAuthResults[t.AuthResult]; !ok {
		return fmt.Errorf("unsupported auth result %q: %w", t.AuthResult, ErrInvalidTransactionState)
	}
	if t.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required: %w", ErrInvalidTransactionState)
	}
	if t.AuthResult == "approved" {
		if err := validateRequiredString("auth code", t.AuthCode); err != nil {
			return err
		}
	}
	if (t.AuthResult == "validation_error" || t.AuthResult == "communication_error") && t.ErrorDetail == "" {
		return fmt.Errorf("error detail is required for %s: %w", t.AuthResult, ErrInvalidTransactionState)
	}
	return nil
}

func validateAmount(amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", ErrInvalidAmount)
	}
	return nil
}
