package ports

// PANMasker masks a PAN to comply with PCI DSS Requirement 3.4.
// Only the first 6 and last 4 digits are visible.
type PANMasker interface {
	// Mask returns a masked version of the PAN (e.g., "411111******1111").
	Mask(pan string) string
}
