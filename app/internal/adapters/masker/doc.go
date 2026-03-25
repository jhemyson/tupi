// Package masker provides a PAN masking adapter that complies with
// PCI DSS Requirement 3.4, which mandates that the Primary Account Number
// (PAN) is rendered unreadable anywhere it is stored. Only the first 6 and
// last 4 digits may be displayed; all other digits must be masked.
package masker
