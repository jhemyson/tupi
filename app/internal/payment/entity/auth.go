package entity

import (
	"fmt"
)

// AuthRequest represents an authorization request sent to the acquiring gateway.
type AuthRequest struct {
	TransactionID string
	MaskedPAN     string
	Amount        int64
	Currency      string
	CVMMethod     byte
	EMVData       []byte
}

// Validate checks that an AuthRequest has valid fields.
// MaskedPAN must contain asterisks to prove it is masked (prevents full PAN transmission).
func (r *AuthRequest) Validate() error {
	if err := validateRequiredString("transaction ID", r.TransactionID); err != nil {
		return err
	}
	if err := validateMaskedPAN(r.MaskedPAN); err != nil {
		return err
	}
	if r.Amount <= 0 {
		return fmt.Errorf("amount must be positive: %w", ErrInvalidAmount)
	}
	if err := validateCurrency(r.Currency); err != nil {
		return err
	}
	if r.CVMMethod == 0x00 {
		return fmt.Errorf("CVM method is required: %w", ErrUnsupportedCVM)
	}
	if len(r.EMVData) == 0 {
		return fmt.Errorf("EMV data is required: %w", ErrInvalidEMVData)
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
	if err := validateResponseCode(r.ResponseCode); err != nil {
		return err
	}
	if r.Approved && r.ResponseCode != "00" {
		return fmt.Errorf("approved responses must use response code 00: %w", ErrInconsistentAuthResponse)
	}
	if !r.Approved && r.ResponseCode == "00" {
		return fmt.Errorf("declined responses cannot use response code 00: %w", ErrInconsistentAuthResponse)
	}
	if r.Approved {
		if err := validateRequiredString("auth code", r.AuthCode); err != nil {
			return err
		}
	}
	return nil
}
