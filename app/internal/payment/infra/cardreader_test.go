package infra

import (
	"errors"
	"testing"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/validator/luhn"
)

func TestCardReaderReadCardValid(t *testing.T) {
	t.Parallel()
	card := NewDefaultCard()
	reader := NewCardReader()
	data, err := reader.ReadCard(card.TLVData())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.PAN == "" {
		t.Error("expected PAN")
	}
	if !luhn.Validate(data.PAN) {
		t.Errorf("PAN %q should pass Luhn", data.PAN)
	}
}

func TestCardReaderMissingTag(t *testing.T) {
	t.Parallel()
	parser := tlv.NewParser()
	data, _ := parser.Encode([]tlv.Element{
		{Tag: []byte{0x5A}, Value: []byte{0x41, 0x11}},
	})
	reader := NewCardReader()
	_, err := reader.ReadCard(data)
	if !errors.Is(err, entity.ErrInvalidTag) {
		t.Errorf("expected ErrInvalidTag, got %v", err)
	}
}

func TestCardReaderMalformedTLV(t *testing.T) {
	t.Parallel()
	reader := NewCardReader()
	_, err := reader.ReadCard([]byte{0x9F})
	if err == nil {
		t.Error("expected error on malformed TLV")
	}
}

func TestDefaultCardTLVData(t *testing.T) {
	t.Parallel()
	card := NewDefaultCard()
	data := card.TLVData()
	if len(data) == 0 {
		t.Error("expected non-empty TLV data")
	}
	if card.PAN() != "4111111111111111" {
		t.Errorf("expected default PAN, got %q", card.PAN())
	}
}
