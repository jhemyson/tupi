// Package masker provides data masking utilities for sensitive information
// such as credit card numbers (PCI DSS Requirement 3.4 compliant).
package masker

import "strings"

// Masker masks sensitive strings by replacing middle characters.
type Masker interface {
	Mask(value string) string
}

// MaskerImpl masks values by showing only the first 6 and last 4 characters,
// replacing everything in between with asterisks.
type MaskerImpl struct{}

var _ Masker = (*MaskerImpl)(nil)

// NewMasker returns a ready-to-use MaskerImpl.
func NewMasker() *MaskerImpl {
	return &MaskerImpl{}
}

// Mask returns a masked version of value. It shows the first 6 and last 4
// characters, replacing everything in between with '*'. Values shorter than
// 10 characters are fully masked. An empty string returns an empty string.
func (m *MaskerImpl) Mask(value string) string {
	n := len(value)
	if n == 0 {
		return ""
	}
	if n < 10 {
		return strings.Repeat("*", n)
	}
	if n == 10 {
		return strings.Repeat("*", n-4) + value[n-4:]
	}

	prefix := value[:6]
	suffix := value[n-4:]
	middle := strings.Repeat("*", n-10)
	return prefix + middle + suffix
}
