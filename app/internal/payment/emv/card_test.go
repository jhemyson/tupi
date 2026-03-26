package emv

import (
	"errors"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
)

func TestExtractPANHappyPath(t *testing.T) {
	t.Parallel()

	card := NewDefaultCard()
	pan, err := ExtractPAN(card.TLVData())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pan != card.PAN() {
		t.Fatalf("ExtractPAN() = %q, want %q", pan, card.PAN())
	}
}

func TestExtractPANMissingTag5A(t *testing.T) {
	t.Parallel()

	parser := tlv.NewParser()
	tlvData, err := parser.Encode([]tlv.Element{
		{Tag: []byte{0x5F, 0x24}, Value: []byte{0x27, 0x12, 0x31}},
	})
	if err != nil {
		t.Fatalf("failed to encode TLV: %v", err)
	}

	_, err = ExtractPAN(tlvData)
	if err == nil {
		t.Fatal("expected error for missing PAN tag")
	}
	if !errors.Is(err, entity.ErrInvalidTag) {
		t.Fatalf("expected error wrapping ErrInvalidTag, got %v", err)
	}
}

func TestCardTLVDataEncodesConfiguredValues(t *testing.T) {
	t.Parallel()

	expiry := time.Date(2027, 12, 1, 0, 0, 0, 0, time.UTC)
	card := NewCard("4111111111111111", expiry, [3]byte{0x1F, 0x03, 0x02})

	pan, err := ExtractPAN(card.TLVData())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pan != "4111111111111111" {
		t.Fatalf("PAN = %q, want %q", pan, "4111111111111111")
	}
}
