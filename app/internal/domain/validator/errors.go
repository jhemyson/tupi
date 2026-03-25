package validator

import (
	"fmt"

	"github.com/jhemyson/emv-processor/internal/domain"
)

// ErrInvalidPAN is returned when a PAN fails format validation (length, digits).
var ErrInvalidPAN = fmt.Errorf("invalid PAN: %w", domain.ErrValidation)

// ErrLuhnFailed is returned when a PAN fails the Luhn checksum.
var ErrLuhnFailed = fmt.Errorf("Luhn check failed: %w", domain.ErrValidation)

// ErrExpiredCard is returned when a card's expiry date is in the past.
var ErrExpiredCard = fmt.Errorf("card expired: %w", domain.ErrValidation)

// ErrUnsupportedCVM is returned when the CVM method is not recognized.
var ErrUnsupportedCVM = fmt.Errorf("unsupported CVM method: %w", domain.ErrValidation)
