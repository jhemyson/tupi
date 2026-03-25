package dto

import "fmt"

// ProcessTransactionInput holds the input data for processing a transaction.
type ProcessTransactionInput struct {
	CardDataHex string
	Amount      float64
	Currency    string
}

// Validate checks that the input has valid fields.
func (i *ProcessTransactionInput) Validate() error {
	if i.CardDataHex == "" {
		return fmt.Errorf("card data hex is required")
	}
	if i.Amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if len(i.Currency) != 3 {
		return fmt.Errorf("currency must be 3 characters")
	}
	return nil
}
