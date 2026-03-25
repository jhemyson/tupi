package dto

import (
	"strings"
	"testing"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
)

func TestNewProcessTransactionOutput(t *testing.T) {
	result := &entity.TransactionResult{
		ID:        "txn-123",
		Approved:  true,
		Reason:    "approved by issuer",
		MaskedPAN: "411111******1111",
		AuthCode:  "ABC123",
	}

	output := NewProcessTransactionOutput(result)

	if output.TransactionID != result.ID {
		t.Errorf("TransactionID = %q, want %q", output.TransactionID, result.ID)
	}
	if output.Approved != result.Approved {
		t.Errorf("Approved = %v, want %v", output.Approved, result.Approved)
	}
	if output.Reason != result.Reason {
		t.Errorf("Reason = %q, want %q", output.Reason, result.Reason)
	}
	if output.MaskedPAN != result.MaskedPAN {
		t.Errorf("MaskedPAN = %q, want %q", output.MaskedPAN, result.MaskedPAN)
	}
	if output.AuthCode != result.AuthCode {
		t.Errorf("AuthCode = %q, want %q", output.AuthCode, result.AuthCode)
	}
}

func TestProcessTransactionOutput_String_Approved(t *testing.T) {
	output := &ProcessTransactionOutput{
		TransactionID: "txn-456",
		Approved:      true,
		Reason:        "approved by issuer",
		MaskedPAN:     "411111******1111",
		AuthCode:      "XYZ789",
	}

	s := output.String()

	if !strings.Contains(s, "APPROVED") {
		t.Errorf("String() should contain APPROVED, got %q", s)
	}
	if strings.Contains(s, "DECLINED") {
		t.Errorf("String() should not contain DECLINED, got %q", s)
	}
	if !strings.Contains(s, "txn-456") {
		t.Errorf("String() should contain transaction ID, got %q", s)
	}
	if !strings.Contains(s, "411111******1111") {
		t.Errorf("String() should contain masked PAN, got %q", s)
	}
	if !strings.Contains(s, "XYZ789") {
		t.Errorf("String() should contain auth code, got %q", s)
	}
}

func TestProcessTransactionOutput_String_Declined(t *testing.T) {
	output := &ProcessTransactionOutput{
		TransactionID: "txn-789",
		Approved:      false,
		Reason:        "insufficient funds",
		MaskedPAN:     "522222******2222",
		AuthCode:      "",
	}

	s := output.String()

	if !strings.Contains(s, "DECLINED") {
		t.Errorf("String() should contain DECLINED, got %q", s)
	}
	if strings.Contains(s, "APPROVED") {
		t.Errorf("String() should not contain APPROVED, got %q", s)
	}
	if !strings.Contains(s, "insufficient funds") {
		t.Errorf("String() should contain reason, got %q", s)
	}
}
