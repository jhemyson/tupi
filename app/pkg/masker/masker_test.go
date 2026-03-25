package masker

import (
	"strings"
	"testing"
)

func TestMask(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "16-digit PAN", value: "4111111111111111", want: "411111******1111"},
		{name: "15-digit Amex", value: "340000000000009", want: "340000*****0009"},
		{name: "empty", value: "", want: ""},
		{name: "short fully masked", value: "12345", want: "*****"},
		{name: "exactly 10", value: "1234567890", want: "******7890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := NewMasker()
			if got := m.Mask(tt.value); got != tt.want {
				t.Errorf("Mask(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestMaskContainsAsterisks(t *testing.T) {
	t.Parallel()
	m := NewMasker()
	values := []string{"4111111111111111", "340000000000009", "12345", "1234567890"}
	for _, v := range values {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			got := m.Mask(v)
			if !strings.Contains(got, "*") {
				t.Errorf("Mask(%q) = %q, expected asterisks", v, got)
			}
		})
	}
}
