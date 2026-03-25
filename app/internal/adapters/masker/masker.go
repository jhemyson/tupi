package masker

import (
	"strings"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that PANMaskerImpl satisfies the ports.PANMasker interface.
var _ ports.PANMasker = (*PANMaskerImpl)(nil)

// PANMaskerImpl masks Primary Account Numbers (PANs) by replacing middle
// digits with asterisks, keeping only the first 6 and last 4 visible.
// For PANs shorter than 10 digits the entire value is masked.
type PANMaskerImpl struct{}

// NewPANMasker returns a ready-to-use PANMaskerImpl.
func NewPANMasker() *PANMaskerImpl {
	return &PANMaskerImpl{}
}

// Mask returns a masked version of pan. It shows the first 6 and last 4
// digits, replacing everything in between with '*'. PANs shorter than 10
// characters are fully masked. An empty string returns an empty string.
func (m *PANMaskerImpl) Mask(pan string) string {
	n := len(pan)
	if n == 0 {
		return ""
	}

	if n < 10 {
		return strings.Repeat("*", n)
	}

	if n == 10 {
		return strings.Repeat("*", n-4) + pan[n-4:]
	}

	prefix := pan[:6]
	suffix := pan[n-4:]
	middle := strings.Repeat("*", n-10)

	return prefix + middle + suffix
}
