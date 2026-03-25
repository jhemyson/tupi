package dto

import "testing"

func TestProcessTransactionInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   ProcessTransactionInput
		wantErr string
	}{
		{
			name: "valid input",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      100.00,
				Currency:    "BRL",
			},
			wantErr: "",
		},
		{
			name: "missing card data hex",
			input: ProcessTransactionInput{
				CardDataHex: "",
				Amount:      100.00,
				Currency:    "BRL",
			},
			wantErr: "card data hex is required",
		},
		{
			name: "zero amount",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      0,
				Currency:    "BRL",
			},
			wantErr: "amount must be positive",
		},
		{
			name: "negative amount",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      -50.00,
				Currency:    "BRL",
			},
			wantErr: "amount must be positive",
		},
		{
			name: "currency too short",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      100.00,
				Currency:    "BR",
			},
			wantErr: "currency must be 3 characters",
		},
		{
			name: "currency too long",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      100.00,
				Currency:    "BRLL",
			},
			wantErr: "currency must be 3 characters",
		},
		{
			name: "empty currency",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				Amount:      100.00,
				Currency:    "",
			},
			wantErr: "currency must be 3 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Errorf("Validate() expected error %q, got nil", tt.wantErr)
				return
			}
			if err.Error() != tt.wantErr {
				t.Errorf("Validate() error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}
