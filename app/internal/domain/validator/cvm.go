package validator

import (
	"context"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// CVM method constants identify the Cardholder Verification Method encoded
// in the first byte of the CVM Results (EMV tag 9F34).
const (
	// CVMPlaintextPIN indicates plaintext PIN verification was performed.
	CVMPlaintextPIN byte = 0x01

	// CVMEncipheredPINOnline indicates online enciphered PIN verification.
	CVMEncipheredPINOnline byte = 0x02

	// CVMPlaintextPINAndSig indicates plaintext PIN plus signature.
	CVMPlaintextPINAndSig byte = 0x03

	// CVMEncipheredPIN indicates offline enciphered PIN verification.
	CVMEncipheredPIN byte = 0x04

	// CVMEncipheredPINAndSig indicates enciphered PIN plus signature.
	CVMEncipheredPINAndSig byte = 0x05

	// CVMSignature indicates signature-based verification.
	CVMSignature byte = 0x1E

	// CVMNoCVM indicates no CVM was required.
	CVMNoCVM byte = 0x1F
)

// CVM result constants represent the outcome of the verification attempt,
// encoded in the second byte of the CVM Results.
const (
	// CVMResultUnknown means the result is not available.
	CVMResultUnknown byte = 0x00

	// CVMResultFailed means the CVM attempt failed.
	CVMResultFailed byte = 0x01

	// CVMResultSuccessful means the CVM attempt succeeded.
	CVMResultSuccessful byte = 0x02
)

// supportedCVMMethods is the set of CVM methods recognised by the validator.
var supportedCVMMethods = map[byte]struct{}{
	CVMPlaintextPIN:        {},
	CVMEncipheredPINOnline: {},
	CVMPlaintextPINAndSig:  {},
	CVMEncipheredPIN:       {},
	CVMEncipheredPINAndSig: {},
	CVMSignature:           {},
	CVMNoCVM:               {},
}

// CVMValidatorImpl validates that the CVM method in a CVM Results triplet is
// one of the recognised EMV methods.
type CVMValidatorImpl struct{}

// Compile-time check that CVMValidatorImpl satisfies ports.CVMValidator.
var _ ports.CVMValidator = (*CVMValidatorImpl)(nil)

// NewCVMValidator returns a ready-to-use CVMValidatorImpl.
func NewCVMValidator() *CVMValidatorImpl {
	return &CVMValidatorImpl{}
}

// Validate checks that the CVM method (first byte of cvmResults) is among the
// supported methods. The second and third bytes are not validated here.
func (v *CVMValidatorImpl) Validate(_ context.Context, cvmResults [3]byte) error {
	method := cvmResults[0]
	if _, ok := supportedCVMMethods[method]; !ok {
		return ErrUnsupportedCVM
	}
	return nil
}
