// Package validator provides card data validation implementations.
package validator

import (
	"context"
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
	"github.com/jhemyson/emv-processor/pkg/validator/luhn"
)

// -- PAN Validator --

var _ usecase.PANValidator = (*PANValidatorImpl)(nil)

// PANValidatorImpl validates a PAN for format and Luhn checksum.
type PANValidatorImpl struct{}

// NewPANValidator returns a new PANValidatorImpl.
func NewPANValidator() *PANValidatorImpl { return &PANValidatorImpl{} }

// Validate checks 13-19 digits and Luhn checksum.
func (v *PANValidatorImpl) Validate(_ context.Context, pan string) error {
	n := len(pan)
	if n < 13 || n > 19 {
		return fmt.Errorf("PAN length %d out of range [13,19]: %w", n, entity.ErrInvalidPAN)
	}
	for i := 0; i < n; i++ {
		if pan[i] < '0' || pan[i] > '9' {
			return fmt.Errorf("PAN contains non-digit at position %d: %w", i, entity.ErrInvalidPAN)
		}
	}
	if !luhn.Validate(pan) {
		return fmt.Errorf("PAN %s…%s: %w", pan[:1], pan[n-1:], entity.ErrLuhnFailed)
	}
	return nil
}

// -- Expiry Validator --

var _ usecase.ExpiryValidator = (*ExpiryValidatorImpl)(nil)

// ExpiryValidatorImpl validates that a card has not expired.
type ExpiryValidatorImpl struct{}

// NewExpiryValidator returns a new ExpiryValidatorImpl.
func NewExpiryValidator() *ExpiryValidatorImpl { return &ExpiryValidatorImpl{} }

// Validate checks the card is not expired (month granularity).
func (v *ExpiryValidatorImpl) Validate(_ context.Context, expiryDate time.Time) error {
	now := time.Now()
	expiryMonth := time.Date(expiryDate.Year(), expiryDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if expiryMonth.Before(currentMonth) {
		return entity.ErrExpiredCard
	}
	return nil
}

// DecodeExpiryDate converts 3-byte BCD YYMMDD to time.Time.
func DecodeExpiryDate(data []byte) (time.Time, error) {
	return bcd.ToExpiry(data)
}

// -- CVM Validator --

// CVM method constants.
const (
	CVMPlaintextPIN        byte = 0x01
	CVMEncipheredPINOnline byte = 0x02
	CVMPlaintextPINAndSig  byte = 0x03
	CVMEncipheredPIN       byte = 0x04
	CVMEncipheredPINAndSig byte = 0x05
	CVMSignature           byte = 0x1E
	CVMNoCVM               byte = 0x1F
)

// CVM result constants.
const (
	CVMResultUnknown    byte = 0x00
	CVMResultFailed     byte = 0x01
	CVMResultSuccessful byte = 0x02
)

var supportedCVMMethods = map[byte]struct{}{
	CVMPlaintextPIN: {}, CVMEncipheredPINOnline: {}, CVMPlaintextPINAndSig: {},
	CVMEncipheredPIN: {}, CVMEncipheredPINAndSig: {}, CVMSignature: {}, CVMNoCVM: {},
}

var _ usecase.CVMValidator = (*CVMValidatorImpl)(nil)

// CVMValidatorImpl validates CVM method bytes.
type CVMValidatorImpl struct{}

// NewCVMValidator returns a new CVMValidatorImpl.
func NewCVMValidator() *CVMValidatorImpl { return &CVMValidatorImpl{} }

// Validate checks the CVM method (first byte) is supported.
func (v *CVMValidatorImpl) Validate(_ context.Context, cvmResults [3]byte) error {
	if _, ok := supportedCVMMethods[cvmResults[0]]; !ok {
		return entity.ErrUnsupportedCVM
	}
	return nil
}
