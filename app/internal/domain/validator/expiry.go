package validator

import (
	"context"
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that ExpiryValidatorImpl implements ports.ExpiryValidator.
var _ ports.ExpiryValidator = (*ExpiryValidatorImpl)(nil)

// ExpiryValidatorImpl validates that a card has not expired.
// The comparison is performed at month granularity: a card is considered
// valid during the entire month indicated by its expiry date.
type ExpiryValidatorImpl struct{}

// NewExpiryValidator returns a new ExpiryValidatorImpl.
func NewExpiryValidator() *ExpiryValidatorImpl {
	return &ExpiryValidatorImpl{}
}

// Validate checks that the card has not expired. A card is valid for the
// entirety of its expiry month; it only becomes expired once the calendar
// month advances past the expiry month.
func (v *ExpiryValidatorImpl) Validate(_ context.Context, expiryDate time.Time) error {
	now := time.Now()

	// Truncate both dates to year+month for comparison.
	expiryMonth := time.Date(expiryDate.Year(), expiryDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	if expiryMonth.Before(currentMonth) {
		return ErrExpiredCard
	}

	return nil
}

// DecodeExpiryDate converts a 3-byte BCD-encoded YYMMDD value into a time.Time.
// The year is interpreted as 20YY (e.g., 0x25 → 2025). Returns an error if
// the input length is not exactly 3 bytes or the month/day values are out of range.
func DecodeExpiryDate(data []byte) (time.Time, error) {
	if len(data) != 3 {
		return time.Time{}, fmt.Errorf("expiry date must be 3 bytes, got %d", len(data))
	}

	year := 2000 + decodeBCD(data[0])
	month := decodeBCD(data[1])
	day := decodeBCD(data[2])

	if month < 1 || month > 12 {
		return time.Time{}, fmt.Errorf("invalid month: %d", month)
	}

	if day < 1 || day > 31 {
		return time.Time{}, fmt.Errorf("invalid day: %d", day)
	}

	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
}

// decodeBCD converts a single BCD-encoded byte into its integer value.
// For example, 0x25 becomes 25.
func decodeBCD(b byte) int {
	return int(b>>4)*10 + int(b&0x0F)
}
