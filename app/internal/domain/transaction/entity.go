package transaction

// Result represents the outcome of processing an EMV transaction.
// It mirrors ports.TransactionResult but lives in the domain layer so that
// internal logic can construct results without importing the ports package
// directly. The MaskedPAN field always contains the masked version of the
// PAN — the full PAN must never be stored here.
type Result struct {
	// ID is the unique transaction identifier (UUID v4).
	ID string

	// Approved indicates whether the issuer approved the transaction.
	Approved bool

	// Reason provides a human-readable explanation of the outcome.
	Reason string

	// MaskedPAN is the PCI DSS compliant masked PAN (e.g., "411111******1111").
	MaskedPAN string

	// AuthCode is the authorization code returned by the gateway when approved.
	AuthCode string
}
