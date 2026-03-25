package ports

import (
	"context"
	"time"
)

// PANValidator validates Primary Account Number format and checksum.
type PANValidator interface {
	// Validate checks that the PAN has 13-19 digits and passes Luhn.
	Validate(ctx context.Context, pan string) error
}

// ExpiryValidator validates card expiry dates.
type ExpiryValidator interface {
	// Validate checks that the card has not expired.
	Validate(ctx context.Context, expiryDate time.Time) error
}

// CVMValidator validates Cardholder Verification Method results.
type CVMValidator interface {
	// Validate checks that the CVM method is supported.
	Validate(ctx context.Context, cvmResults [3]byte) error
}

// CardValidator validates all aspects of a card (PAN, expiry, CVM).
type CardValidator interface {
	// ValidateCard runs all card validations in sequence.
	ValidateCard(ctx context.Context, card *CardData) error
}
