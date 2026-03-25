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
				AmountStr:   "100.00",
				Currency:    "BRL",
			},
			wantErr: "",
		},
		{
			name: "missing card data hex",
			input: ProcessTransactionInput{
				CardDataHex: "",
				AmountStr:   "100.00",
				Currency:    "BRL",
			},
			wantErr: "card data hex is required",
		},
		{
			name: "empty amount",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				AmountStr:   "",
				Currency:    "BRL",
			},
			wantErr: "amount is required",
		},
		{
			name: "whitespace-only amount",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				AmountStr:   "   ",
				Currency:    "BRL",
			},
			wantErr: "amount is required",
		},
		{
			name: "currency too short",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				AmountStr:   "100.00",
				Currency:    "BR",
			},
			wantErr: "currency must be 3 characters",
		},
		{
			name: "currency too long",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				AmountStr:   "100.00",
				Currency:    "BRLL",
			},
			wantErr: "currency must be 3 characters",
		},
		{
			name: "empty currency",
			input: ProcessTransactionInput{
				CardDataHex: "5A08411111111111111F",
				AmountStr:   "100.00",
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

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "123.45", input: "123.45", want: 12345},
		{name: "100", input: "100", want: 10000},
		{name: "100.5", input: "100.5", want: 10050},
		{name: "0.01", input: "0.01", want: 1},
		{name: "0.001 too many decimals", input: "0.001", wantErr: true},
		{name: "empty string", input: "", wantErr: true},
		{name: "negative", input: "-1.00", wantErr: true},
		{name: "abc", input: "abc", wantErr: true},
		{name: "0.00 zero amount", input: "0.00", wantErr: true},
		{name: "whitespace trimmed", input: " 100.00 ", want: 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &ProcessTransactionInput{AmountStr: tt.input}
			got, err := i.ParseAmount()
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseAmount(%q) expected error, got %d", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Errorf("ParseAmount(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("ParseAmount(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
