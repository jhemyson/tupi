package entity

import (
	"fmt"
	"time"
)

// CardData holds the extracted data from an EMV chip card.
type CardData struct {
	PAN        string
	ExpiryDate time.Time
	CVMResults [3]byte
}

// Validate checks that a CardData instance has valid fields.
func (c *CardData) Validate() error {
	if err := validateRequiredString("PAN", c.PAN); err != nil {
		return err
	}
	if c.ExpiryDate.IsZero() {
		return fmt.Errorf("expiry date is required: %w", ErrInvalidExpiryDate)
	}
	return nil
}
