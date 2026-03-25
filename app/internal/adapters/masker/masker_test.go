package masker_test

import (
	"strings"
	"testing"

	"github.com/jhemyson/emv-processor/internal/adapters/masker"
)

func TestMask(t *testing.T) {
	t.Parallel()

	m := masker.NewPANMasker()

	tests := []struct {
		name string
		pan  string
		want string
	}{
		{
			name: "16-digit Visa PAN",
			pan:  "4111111111111111",
			want: "411111******1111",
		},
		{
			name: "15-digit Amex PAN",
			pan:  "340000000000009",
			want: "340000*****0009",
		},
		{
			name: "empty string",
			pan:  "",
			want: "",
		},
		{
			name: "short PAN fully masked",
			pan:  "12345",
			want: "*****",
		},
		{
			name: "exactly 10 chars edge case",
			pan:  "1234567890",
			want: "******7890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := m.Mask(tt.pan)
			if got != tt.want {
				t.Errorf("Mask(%q) = %q, want %q", tt.pan, got, tt.want)
			}
		})
	}
}

func TestMask_ContainsAsterisks_WhenNonEmpty(t *testing.T) {
	t.Parallel()

	m := masker.NewPANMasker()

	pans := []string{
		"4111111111111111",
		"340000000000009",
		"12345",
		"1234567890",
	}

	for _, pan := range pans {
		t.Run(pan, func(t *testing.T) {
			t.Parallel()

			got := m.Mask(pan)
			if !strings.Contains(got, "*") {
				t.Errorf("Mask(%q) = %q, expected result to contain asterisks", pan, got)
			}
		})
	}
}
