package dto

import (
	"fmt"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

// ProcessTransactionOutput holds the output data from processing a transaction.
type ProcessTransactionOutput struct {
	TransactionID string
	Approved      bool
	Reason        string
	MaskedPAN     string
	AuthCode      string
}

// NewProcessTransactionOutput creates an output DTO from a TransactionResult.
func NewProcessTransactionOutput(result *entity.TransactionResult) *ProcessTransactionOutput {
	return &ProcessTransactionOutput{
		TransactionID: result.ID,
		Approved:      result.Approved,
		Reason:        result.Reason,
		MaskedPAN:     result.MaskedPAN,
		AuthCode:      result.AuthCode,
	}
}

// String returns a human-readable representation of the transaction result.
func (o *ProcessTransactionOutput) String() string {
	status := "DECLINED"
	if o.Approved {
		status = "APPROVED"
	}
	return fmt.Sprintf("Transaction %s: %s | PAN: %s | Reason: %s | AuthCode: %s",
		o.TransactionID, status, o.MaskedPAN, o.Reason, o.AuthCode)
}
