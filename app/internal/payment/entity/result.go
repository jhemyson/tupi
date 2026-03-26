package entity

import (
	"fmt"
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
	if err := validateRequiredString("ID", r.ID); err != nil {
		return err
	}
	if err := validateMaskedPAN(r.MaskedPAN); err != nil {
		return err
	}
	if err := validateResponseCode(r.Reason); err != nil {
		return err
	}
	if r.Approved && r.Reason != "00" {
		return fmt.Errorf("approved results must use response code 00: %w", ErrInconsistentAuthResponse)
	}
	if !r.Approved && r.Reason == "00" {
		return fmt.Errorf("declined results cannot use response code 00: %w", ErrInconsistentAuthResponse)
	}
	if r.Approved {
		if err := validateRequiredString("auth code", r.AuthCode); err != nil {
			return err
		}
	}
	return nil
}
