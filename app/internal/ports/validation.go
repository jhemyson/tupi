package ports

import (
	"errors"
	"fmt"
	"strings"
)

// Validator is implemented by types that can validate their own state.
type Validator interface {
	Validate() error
}

// Validate checks that a CardData instance has valid fields.
func (c *CardData) Validate() error {
	if c.PAN == "" {
		return fmt.Errorf("PAN is required: %w", errValidation)
	}
	if c.ExpiryDate.IsZero() {
		return fmt.Errorf("expiry date is required: %w", errValidation)
	}
	return nil
}

// Validate checks that an AuthRequest has valid fields.
// MaskedPAN must contain asterisks to prove it is masked (prevents full PAN transmission).
func (r *AuthRequest) Validate() error {
	if r.TransactionID == "" {
		return fmt.Errorf("transaction ID is required: %w", errValidation)
	}
	if r.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", errValidation)
	}
	if !strings.Contains(r.MaskedPAN, "*") {
		return fmt.Errorf("MaskedPAN must contain asterisks (got full PAN?): %w", errValidation)
	}
	if r.Amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", errValidation)
	}
	if len(r.Currency) != 3 {
		return fmt.Errorf("currency must be 3 characters: %w", errValidation)
	}
	return nil
}

// Validate checks that an AuthResponse has valid fields.
func (r *AuthResponse) Validate() error {
	if r.ResponseCode == "" {
		return fmt.Errorf("response code is required: %w", errValidation)
	}
	return nil
}

// Validate checks that a TransactionRecord has valid fields.
// MaskedPAN must contain asterisks to prevent storing full PAN (PCI DSS).
func (t *TransactionRecord) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("ID is required: %w", errValidation)
	}
	if t.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", errValidation)
	}
	if !strings.Contains(t.MaskedPAN, "*") {
		return fmt.Errorf("MaskedPAN must contain asterisks (got full PAN?): %w", errValidation)
	}
	if t.Amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", errValidation)
	}
	if t.AuthResult == "" {
		return fmt.Errorf("auth result is required: %w", errValidation)
	}
	return nil
}

// Validate checks that a TransactionResult has valid fields.
func (r *TransactionResult) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("ID is required: %w", errValidation)
	}
	if r.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", errValidation)
	}
	return nil
}

// Validate checks that a TLVElement has valid fields.
func (e *TLVElement) Validate() error {
	if len(e.Tag) == 0 {
		return fmt.Errorf("tag is required: %w", errValidation)
	}
	return nil
}

// errValidation is a package-level sentinel for validation errors in ports.
var errValidation = errors.New("validation error")
