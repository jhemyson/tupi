package validator

import (
	"context"
	"fmt"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time interface compliance checks.
var _ ports.BCDDecoder = (*BCDDecoderImpl)(nil)
var _ ports.PANValidator = (*PANValidatorImpl)(nil)

// BCDDecoderImpl converts Binary-Coded Decimal encoded bytes into digit strings.
type BCDDecoderImpl struct{}

// NewBCDDecoder returns a new BCDDecoderImpl.
func NewBCDDecoder() *BCDDecoderImpl {
	return &BCDDecoderImpl{}
}

// Decode converts BCD-encoded bytes to a string of decimal digits.
// Each byte encodes two nibbles (high and low). Nibbles equal to 0xF
// are treated as padding and removed from the output.
func (d *BCDDecoderImpl) Decode(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	buf := make([]byte, 0, len(data)*2)

	for _, b := range data {
		high := b >> 4
		low := b & 0x0F

		if high != 0x0F {
			buf = append(buf, '0'+high)
		}
		if low != 0x0F {
			buf = append(buf, '0'+low)
		}
	}

	return string(buf)
}

// PANValidatorImpl validates a Primary Account Number for format and Luhn checksum.
type PANValidatorImpl struct{}

// NewPANValidator returns a new PANValidatorImpl.
func NewPANValidator() *PANValidatorImpl {
	return &PANValidatorImpl{}
}

// Validate checks that pan contains only digits, has a length between 13 and 19
// inclusive, and passes the Luhn checksum. It returns ErrInvalidPAN for format
// violations and ErrLuhnFailed when the checksum does not match.
func (v *PANValidatorImpl) Validate(_ context.Context, pan string) error {
	n := len(pan)
	if n < 13 || n > 19 {
		return fmt.Errorf("PAN length %d out of range [13,19]: %w", n, ErrInvalidPAN)
	}

	for i := 0; i < n; i++ {
		if pan[i] < '0' || pan[i] > '9' {
			return fmt.Errorf("PAN contains non-digit at position %d: %w", i, ErrInvalidPAN)
		}
	}

	if !ValidateLuhn(pan) {
		return fmt.Errorf("PAN %s…%s: %w", pan[:1], pan[n-1:], ErrLuhnFailed)
	}

	return nil
}
