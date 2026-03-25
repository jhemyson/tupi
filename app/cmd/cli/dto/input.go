package dto

import (
	"fmt"
	"strconv"
	"strings"
)

// ProcessTransactionInput holds the input data for processing a transaction.
type ProcessTransactionInput struct {
	CardDataHex string
	AmountStr   string
	Currency    string
}

// ParseAmount converts the human-readable amount string (e.g. "123.45") to
// centavos as int64 WITHOUT any float64 intermediate — pure string/integer parsing.
func (i *ProcessTransactionInput) ParseAmount() (int64, error) {
	s := strings.TrimSpace(i.AmountStr)
	if s == "" {
		return 0, fmt.Errorf("amount is required")
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("amount must not be negative")
	}

	parts := strings.SplitN(s, ".", 2)

	intPart, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount: %w", err)
	}

	var centavos int64
	if len(parts) == 1 {
		centavos = intPart * 100
	} else {
		dec := parts[1]
		switch len(dec) {
		case 1:
			d, err := strconv.ParseInt(dec, 10, 64)
			if err != nil {
				return 0, fmt.Errorf("invalid amount: %w", err)
			}
			centavos = intPart*100 + d*10
		case 2:
			d, err := strconv.ParseInt(dec, 10, 64)
			if err != nil {
				return 0, fmt.Errorf("invalid amount: %w", err)
			}
			centavos = intPart*100 + d
		default:
			return 0, fmt.Errorf("amount must have at most 2 decimal places")
		}
	}

	if centavos <= 0 {
		return 0, fmt.Errorf("amount must be positive")
	}
	return centavos, nil
}

// Validate checks that the input has valid fields.
func (i *ProcessTransactionInput) Validate() error {
	if i.CardDataHex == "" {
		return fmt.Errorf("card data hex is required")
	}
	if strings.TrimSpace(i.AmountStr) == "" {
		return fmt.Errorf("amount is required")
	}
	if len(i.Currency) != 3 {
		return fmt.Errorf("currency must be 3 characters")
	}
	return nil
}
