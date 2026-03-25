package ports

import "context"

// TransactionResult represents the outcome of processing an EMV transaction.
type TransactionResult struct {
	ID        string
	Approved  bool
	Reason    string
	MaskedPAN string
	AuthCode  string
}

// TransactionProcessor orchestrates the full EMV transaction flow.
type TransactionProcessor interface {
	// Process executes the 6-step EMV transaction flow:
	// 1. Parse TLV data into CardData
	// 2. Validate card (PAN, expiry, CVM)
	// 3. Mask PAN
	// 4. Send authorization to gateway
	// 5. Save transaction record
	// 6. Return result
	Process(ctx context.Context, tlvData []byte, amount float64, currency string) (*TransactionResult, error)
}
