package validator

import (
	"context"
	"errors"
	"testing"
)

func TestCVMValidator_Validate(t *testing.T) {
	t.Parallel()

	v := NewCVMValidator()
	ctx := context.Background()

	tests := []struct {
		name      string
		input     [3]byte
		wantErr   bool
		targetErr error
	}{
		// Supported methods — should pass regardless of result bytes.
		{name: "plaintext PIN / result unknown", input: [3]byte{CVMPlaintextPIN, CVMResultUnknown, 0x00}, wantErr: false},
		{name: "enciphered PIN online / result failed", input: [3]byte{CVMEncipheredPINOnline, CVMResultFailed, 0x00}, wantErr: false},
		{name: "plaintext PIN and sig / result successful", input: [3]byte{CVMPlaintextPINAndSig, CVMResultSuccessful, 0x00}, wantErr: false},
		{name: "enciphered PIN / arbitrary bytes", input: [3]byte{CVMEncipheredPIN, 0xAB, 0xCD}, wantErr: false},
		{name: "enciphered PIN and sig / zero result", input: [3]byte{CVMEncipheredPINAndSig, 0x00, 0x00}, wantErr: false},
		{name: "signature / result successful", input: [3]byte{CVMSignature, CVMResultSuccessful, 0xFF}, wantErr: false},
		{name: "no CVM / result unknown", input: [3]byte{CVMNoCVM, CVMResultUnknown, 0x00}, wantErr: false},

		// Supported methods with varied 2nd and 3rd bytes.
		{name: "plaintext PIN / high result bytes", input: [3]byte{CVMPlaintextPIN, 0xFF, 0xFF}, wantErr: false},
		{name: "signature / mid result bytes", input: [3]byte{CVMSignature, 0x80, 0x40}, wantErr: false},

		// Unsupported methods.
		{name: "unsupported 0x00", input: [3]byte{0x00, 0x00, 0x00}, wantErr: true, targetErr: ErrUnsupportedCVM},
		{name: "unsupported 0xFF", input: [3]byte{0xFF, 0x00, 0x00}, wantErr: true, targetErr: ErrUnsupportedCVM},
		{name: "unsupported 0x20", input: [3]byte{0x20, 0x02, 0x00}, wantErr: true, targetErr: ErrUnsupportedCVM},
		{name: "unsupported 0x10", input: [3]byte{0x10, 0x01, 0x01}, wantErr: true, targetErr: ErrUnsupportedCVM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := v.Validate(ctx, tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Validate(%v) = nil, want error", tt.input)
				}
				if tt.targetErr != nil && !errors.Is(err, tt.targetErr) {
					t.Errorf("Validate(%v) error = %v, want %v", tt.input, err, tt.targetErr)
				}
			} else {
				if err != nil {
					t.Errorf("Validate(%v) = %v, want nil", tt.input, err)
				}
			}
		})
	}
}
