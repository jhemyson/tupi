package validator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jhemyson/emv-processor/internal/domain/validator"
)

func TestBCDDecoder_Decode(t *testing.T) {
	t.Parallel()

	dec := validator.NewBCDDecoder()

	tests := []struct {
		name string
		data []byte
		want string
	}{
		{
			name: "full PAN bytes",
			data: []byte{0x49, 0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34},
			want: "4912345678901234",
		},
		{
			name: "trailing 0xF padding removal",
			data: []byte{0x49, 0x12, 0x34, 0x56, 0x78, 0x9F},
			want: "49123456789",
		},
		{
			name: "zero byte",
			data: []byte{0x00},
			want: "00",
		},
		{
			name: "empty input",
			data: []byte{},
			want: "",
		},
		{
			name: "nil input",
			data: nil,
			want: "",
		},
		{
			name: "leading 0xF padding removal",
			data: []byte{0xF4, 0x12},
			want: "412",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := dec.Decode(tc.data)
			if got != tc.want {
				t.Errorf("Decode(%#v) = %q, want %q", tc.data, got, tc.want)
			}
		})
	}
}

func TestPANValidator_Validate(t *testing.T) {
	t.Parallel()

	v := validator.NewPANValidator()
	ctx := context.Background()

	tests := []struct {
		name    string
		pan     string
		wantErr error
	}{
		{
			name:    "valid Visa",
			pan:     "4111111111111111",
			wantErr: nil,
		},
		{
			name:    "valid 13-digit PAN",
			pan:     "4000000000006",
			wantErr: nil,
		},
		{
			name:    "valid 19-digit PAN",
			pan:     "4111111111111111110",
			wantErr: nil,
		},
		{
			name:    "invalid Luhn checksum",
			pan:     "4111111111111112",
			wantErr: validator.ErrLuhnFailed,
		},
		{
			name:    "too short less than 13",
			pan:     "411111111111",
			wantErr: validator.ErrInvalidPAN,
		},
		{
			name:    "too long greater than 19",
			pan:     "41111111111111111111",
			wantErr: validator.ErrInvalidPAN,
		},
		{
			name:    "empty string",
			pan:     "",
			wantErr: validator.ErrInvalidPAN,
		},
		{
			name:    "non-numeric characters",
			pan:     "4111-1111-1111-1111",
			wantErr: validator.ErrInvalidPAN,
		},
		{
			name:    "letters in PAN",
			pan:     "411111111111ABCD",
			wantErr: validator.ErrInvalidPAN,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := v.Validate(ctx, tc.pan)

			if tc.wantErr == nil {
				if err != nil {
					t.Errorf("Validate(%q) unexpected error: %v", tc.pan, err)
				}
				return
			}

			if err == nil {
				t.Fatalf("Validate(%q) = nil, want %v", tc.pan, tc.wantErr)
			}

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Validate(%q) = %v, want %v", tc.pan, err, tc.wantErr)
			}
		})
	}
}
