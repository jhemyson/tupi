package cardreader

import (
	"testing"

	paymentemv "github.com/jhemyson/emv-processor/internal/payment/emv"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
)

func TestReadCardHappyPath(t *testing.T) {
	t.Parallel()
	card := paymentemv.NewDefaultCard()
	reader := NewReader()
	data, err := reader.ReadCard(card.TLVData())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.PAN != card.PAN() {
		t.Errorf("PAN = %q, want %q", data.PAN, card.PAN())
	}
}

func TestReadCardMissingExpiry(t *testing.T) {
	t.Parallel()
	parser := tlv.NewParser()
	elements := []tlv.Element{
		{Tag: []byte{0x5A}, Value: []byte{0x41, 0x11}},
	}
	tlvData, _ := parser.Encode(elements)

	reader := NewReader()
	_, err := reader.ReadCard(tlvData)
	if err == nil {
		t.Fatal("expected error for missing expiry tag")
	}
}
