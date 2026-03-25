package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

type fakePANValidator struct{ err error }

func (f *fakePANValidator) Validate(_ context.Context, _ string) error { return f.err }

type fakeExpiryValidator struct{ err error }

func (f *fakeExpiryValidator) Validate(_ context.Context, _ time.Time) error { return f.err }

type fakeCVMValidator struct{ err error }

func (f *fakeCVMValidator) Validate(_ context.Context, _ [3]byte) error { return f.err }

func TestCompositeValidatorAllPass(t *testing.T) {
	t.Parallel()
	v := NewCompositeCardValidator(
		&fakePANValidator{},
		&fakeExpiryValidator{},
		&fakeCVMValidator{},
	)
	card := &entity.CardData{PAN: "4111111111111111", ExpiryDate: time.Now().AddDate(1, 0, 0)}
	if err := v.ValidateCard(context.Background(), card); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCompositeValidatorPANFails(t *testing.T) {
	t.Parallel()
	panErr := errors.New("invalid PAN")
	v := NewCompositeCardValidator(
		&fakePANValidator{err: panErr},
		&fakeExpiryValidator{},
		&fakeCVMValidator{},
	)
	card := &entity.CardData{PAN: "bad"}
	err := v.ValidateCard(context.Background(), card)
	if !errors.Is(err, panErr) {
		t.Errorf("expected PAN error, got %v", err)
	}
}

func TestCompositeValidatorExpiryFails(t *testing.T) {
	t.Parallel()
	expiryErr := errors.New("expired")
	v := NewCompositeCardValidator(
		&fakePANValidator{},
		&fakeExpiryValidator{err: expiryErr},
		&fakeCVMValidator{},
	)
	card := &entity.CardData{PAN: "4111111111111111"}
	err := v.ValidateCard(context.Background(), card)
	if !errors.Is(err, expiryErr) {
		t.Errorf("expected expiry error, got %v", err)
	}
}

func TestCompositeValidatorCVMFails(t *testing.T) {
	t.Parallel()
	cvmErr := errors.New("bad CVM")
	v := NewCompositeCardValidator(
		&fakePANValidator{},
		&fakeExpiryValidator{},
		&fakeCVMValidator{err: cvmErr},
	)
	card := &entity.CardData{PAN: "4111111111111111", ExpiryDate: time.Now()}
	err := v.ValidateCard(context.Background(), card)
	if !errors.Is(err, cvmErr) {
		t.Errorf("expected CVM error, got %v", err)
	}
}
