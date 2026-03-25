package validator

import "testing"

func TestValidateLuhn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		number string
		want   bool
	}{
		{name: "valid Visa", number: "4111111111111111", want: true},
		{name: "valid Visa 2", number: "4532015112830366", want: true},
		{name: "valid Mastercard", number: "5500000000000004", want: true},
		{name: "valid Amex", number: "340000000000009", want: true},
		{name: "bad checksum", number: "4111111111111112", want: false},
		{name: "empty string", number: "", want: false},
		{name: "non-digit characters", number: "abc", want: false},
		{name: "dashes", number: "123-456", want: false},
		{name: "single digit", number: "0", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ValidateLuhn(tt.number)
			if got != tt.want {
				t.Errorf("ValidateLuhn(%q) = %v, want %v", tt.number, got, tt.want)
			}
		})
	}
}
