package entity

import (
	"fmt"
	"strings"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

func validateRequiredString(fieldName, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required: %w", fieldName, sharederrors.ErrValidation)
	}
	return nil
}

func validateMaskedPAN(value string) error {
	if err := validateRequiredString("masked PAN", value); err != nil {
		return err
	}
	if !strings.Contains(value, "*") {
		return fmt.Errorf("MaskedPAN must contain asterisks (got full PAN?): %w", sharederrors.ErrValidation)
	}
	return nil
}

func validateCurrency(value string) error {
	if err := validateRequiredString("currency", value); err != nil {
		return err
	}
	if len(value) != 3 {
		return fmt.Errorf("currency must be 3 characters: %w", sharederrors.ErrValidation)
	}
	return nil
}

func validateResponseCode(value string) error {
	if err := validateRequiredString("response code", value); err != nil {
		return err
	}
	if len(value) != 2 {
		return fmt.Errorf("response code must be 2 characters: %w", sharederrors.ErrValidation)
	}
	return nil
}
