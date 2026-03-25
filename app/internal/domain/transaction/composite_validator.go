package transaction

import (
	"context"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that CompositeCardValidator satisfies ports.CardValidator.
var _ ports.CardValidator = (*CompositeCardValidator)(nil)

// CompositeCardValidator validates all aspects of a card by delegating to
// specialised validators for PAN, expiry, and CVM in sequence. Validation
// stops at the first error encountered (fail-fast).
type CompositeCardValidator struct {
	panValidator    ports.PANValidator
	expiryValidator ports.ExpiryValidator
	cvmValidator    ports.CVMValidator
}

// NewCompositeCardValidator creates a CompositeCardValidator wired to the
// given specialised validators.
func NewCompositeCardValidator(
	pan ports.PANValidator,
	expiry ports.ExpiryValidator,
	cvm ports.CVMValidator,
) *CompositeCardValidator {
	return &CompositeCardValidator{
		panValidator:    pan,
		expiryValidator: expiry,
		cvmValidator:    cvm,
	}
}

// ValidateCard runs PAN, expiry, and CVM validation in order and returns the
// first error encountered.
func (v *CompositeCardValidator) ValidateCard(ctx context.Context, card *ports.CardData) error {
	if err := v.panValidator.Validate(ctx, card.PAN); err != nil {
		return err
	}
	if err := v.expiryValidator.Validate(ctx, card.ExpiryDate); err != nil {
		return err
	}
	if err := v.cvmValidator.Validate(ctx, card.CVMResults); err != nil {
		return err
	}
	return nil
}
