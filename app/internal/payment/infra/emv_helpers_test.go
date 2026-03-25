package infra

import (
	"errors"
	"testing"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
)

func TestExtractPAN_HappyPath(t *testing.T) {
	card := NewDefaultCard()
	tlvData := card.TLVData()

	pan, err := ExtractPAN(tlvData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := card.PAN()
	if pan != want {
		t.Errorf("ExtractPAN() = %q, want %q", pan, want)
	}
}

func TestExtractPAN_MissingTag5A(t *testing.T) {
	// Build TLV data with only tag 5F24 (expiry), no tag 5A (PAN).
	parser := tlv.NewParser()
	elements := []tlv.Element{
		{Tag: []byte{0x5F, 0x24}, Value: []byte{0x27, 0x12, 0x31}},
	}
	tlvData, err := parser.Encode(elements)
	if err != nil {
		t.Fatalf("failed to encode TLV: %v", err)
	}

	_, extractErr := ExtractPAN(tlvData)
	if extractErr == nil {
		t.Fatal("expected error for missing tag 5A, got nil")
	}
	if !errors.Is(extractErr, entity.ErrInvalidTag) {
		t.Errorf("expected error wrapping ErrInvalidTag, got: %v", extractErr)
	}
}
