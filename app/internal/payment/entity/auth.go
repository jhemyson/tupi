package entity

import (
	"fmt"
	"strings"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

// AuthRequest represents an authorization request sent to the acquiring gateway.
type AuthRequest struct {
	TransactionID string
	MaskedPAN     string
	Amount        float64
	Currency      string
	CVMMethod     byte
	EMVData       []byte
}

// Validate checks that an AuthRequest has valid fields.
// MaskedPAN must contain asterisks to prove it is masked (prevents full PAN transmission).
func (r *AuthRequest) Validate() error {
	if r.TransactionID == "" {
		return fmt.Errorf("transaction ID is required: %w", sharederrors.ErrValidation)
	}
	if r.MaskedPAN == "" {
		return fmt.Errorf("masked PAN is required: %w", sharederrors.ErrValidation)
	}
	if !strings.Contains(r.MaskedPAN, "*") {
		return fmt.Errorf("MaskedPAN must contain asterisks (got full PAN?): %w", sharederrors.ErrValidation)
	}
	if r.Amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", sharederrors.ErrValidation)
	}
	if len(r.Currency) != 3 {
		return fmt.Errorf("currency must be 3 characters: %w", sharederrors.ErrValidation)
	}
	return nil
}

// AuthResponse represents the gateway's response to an authorization request.
type AuthResponse struct {
	Approved     bool
	ResponseCode string
	AuthCode     string
}

// Validate checks that an AuthResponse has valid fields.
func (r *AuthResponse) Validate() error {
	if r.ResponseCode == "" {
		return fmt.Errorf("response code is required: %w", sharederrors.ErrValidation)
	}
	return nil
}
