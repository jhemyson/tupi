package validator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

func TestPANValidatorValid(t *testing.T) {
	t.Parallel()
	v := NewPANValidator()
	if err := v.Validate(context.Background(), "4111111111111111"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPANValidatorTooShort(t *testing.T) {
	t.Parallel()
	v := NewPANValidator()
	err := v.Validate(context.Background(), "123")
	if !errors.Is(err, entity.ErrInvalidPAN) {
		t.Errorf("expected ErrInvalidPAN, got %v", err)
	}
}

func TestPANValidatorLuhnFailed(t *testing.T) {
	t.Parallel()
	v := NewPANValidator()
	err := v.Validate(context.Background(), "4111111111111112")
	if !errors.Is(err, entity.ErrLuhnFailed) {
		t.Errorf("expected ErrLuhnFailed, got %v", err)
	}
}

func TestExpiryValidatorValid(t *testing.T) {
	t.Parallel()
	v := NewExpiryValidator()
	if err := v.Validate(context.Background(), time.Now().AddDate(1, 0, 0)); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExpiryValidatorExpired(t *testing.T) {
	t.Parallel()
	v := NewExpiryValidator()
	err := v.Validate(context.Background(), time.Now().AddDate(-1, 0, 0))
	if !errors.Is(err, entity.ErrExpiredCard) {
		t.Errorf("expected ErrExpiredCard, got %v", err)
	}
}

func TestExpiryValidatorCurrentMonth(t *testing.T) {
	t.Parallel()
	v := NewExpiryValidator()
	now := time.Now()
	currentMonth := time.Date(now.Year(), now.Month(), 15, 0, 0, 0, 0, time.UTC)
	if err := v.Validate(context.Background(), currentMonth); err != nil {
		t.Errorf("current month should be valid: %v", err)
	}
}

func TestCVMValidatorSupported(t *testing.T) {
	t.Parallel()
	v := NewCVMValidator()
	methods := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x1E, 0x1F}
	for _, m := range methods {
		if err := v.Validate(context.Background(), [3]byte{m, 0x00, 0x02}); err != nil {
			t.Errorf("method 0x%02X should be supported: %v", m, err)
		}
	}
}

func TestCVMValidatorUnsupported(t *testing.T) {
	t.Parallel()
	v := NewCVMValidator()
	unsupported := []byte{0x00, 0xFF, 0x20, 0x10}
	for _, m := range unsupported {
		err := v.Validate(context.Background(), [3]byte{m, 0x00, 0x00})
		if !errors.Is(err, entity.ErrUnsupportedCVM) {
			t.Errorf("method 0x%02X should be unsupported, got %v", m, err)
		}
	}
}

func TestDecodeExpiryDateValid(t *testing.T) {
	t.Parallel()
	dt, err := DecodeExpiryDate([]byte{0x26, 0x06, 0x30})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dt.Year() != 2026 || dt.Month() != 6 {
		t.Errorf("expected 2026-06, got %v", dt)
	}
}

func TestDecodeExpiryDateInvalid(t *testing.T) {
	t.Parallel()
	_, err := DecodeExpiryDate([]byte{0x26, 0x00, 0x15})
	if err == nil {
		t.Error("expected error for month 0")
	}
}
