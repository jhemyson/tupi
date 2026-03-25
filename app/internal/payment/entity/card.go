package entity

import (
	"fmt"
	"time"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

// CardData holds the extracted data from an EMV chip card.
type CardData struct {
	PAN        string
	ExpiryDate time.Time
	CVMResults [3]byte
}

// Validate checks that a CardData instance has valid fields.
func (c *CardData) Validate() error {
	if c.PAN == "" {
		return fmt.Errorf("PAN is required: %w", sharederrors.ErrValidation)
	}
	if c.ExpiryDate.IsZero() {
		return fmt.Errorf("expiry date is required: %w", sharederrors.ErrValidation)
	}
	return nil
}
