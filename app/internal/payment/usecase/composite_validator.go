package usecase

import (
	"context"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

var _ CardValidator = (*CompositeCardValidator)(nil)

// CompositeCardValidator composes PAN, Expiry, and CVM validators
// into a single CardValidator. Executes in order, fail-fast.
type CompositeCardValidator struct {
	panValidator    PANValidator
	expiryValidator ExpiryValidator
	cvmValidator    CVMValidator
}

// NewCompositeCardValidator creates a CompositeCardValidator from
// the individual validators.
func NewCompositeCardValidator(pan PANValidator, expiry ExpiryValidator, cvm CVMValidator) *CompositeCardValidator {
	return &CompositeCardValidator{
		panValidator:    pan,
		expiryValidator: expiry,
		cvmValidator:    cvm,
	}
}

// ValidateCard runs PAN, Expiry, and CVM validations in sequence.
// Returns the first error encountered.
func (v *CompositeCardValidator) ValidateCard(ctx context.Context, card *entity.CardData) error {
	if err := v.panValidator.Validate(ctx, card.PAN); err != nil {
		return err
	}
	if err := v.expiryValidator.Validate(ctx, card.ExpiryDate); err != nil {
		return err
	}
	return v.cvmValidator.Validate(ctx, card.CVMResults)
}
