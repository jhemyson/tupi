package emv

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/domain/validator"
	"github.com/jhemyson/emv-processor/internal/ports"
)

func TestNewDefaultCard(t *testing.T) {
	t.Parallel()

	card := NewDefaultCard()

	if card.PAN() != "4111111111111111" {
		t.Errorf("expected PAN 4111111111111111, got %s", card.PAN())
	}

	if !validator.ValidateLuhn(card.PAN()) {
		t.Error("default card PAN does not pass Luhn validation")
	}

	if !card.ExpiryDate().After(time.Now()) {
		t.Error("expected expiry date to be in the future")
	}

	cvm := card.CVMResults()
	if cvm == [3]byte{} {
		t.Error("expected non-zero CVM results")
	}
}

func TestNewCard(t *testing.T) {
	t.Parallel()

	pan := "5500000000000004"
	expiry := time.Date(2028, 12, 31, 0, 0, 0, 0, time.UTC)
	cvm := [3]byte{0x42, 0x03, 0x01}

	card := NewCard(pan, expiry, cvm)

	if card.PAN() != pan {
		t.Errorf("expected PAN %s, got %s", pan, card.PAN())
	}
	if !card.ExpiryDate().Equal(expiry) {
		t.Errorf("expected expiry %v, got %v", expiry, card.ExpiryDate())
	}
	if card.CVMResults() != cvm {
		t.Errorf("expected CVM %v, got %v", cvm, card.CVMResults())
	}
}

func TestTLVData(t *testing.T) {
	t.Parallel()

	card := NewDefaultCard()
	data := card.TLVData()

	if len(data) == 0 {
		t.Fatal("TLVData returned empty bytes")
	}

	parser := NewTLVParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("failed to parse TLVData output: %v", err)
	}

	tagFound := map[string]bool{
		"5A":   false,
		"5F24": false,
		"9F34": false,
	}

	for _, elem := range elements {
		switch {
		case len(elem.Tag) == 1 && elem.Tag[0] == 0x5A:
			tagFound["5A"] = true
		case len(elem.Tag) == 2 && elem.Tag[0] == 0x5F && elem.Tag[1] == 0x24:
			tagFound["5F24"] = true
		case len(elem.Tag) == 2 && elem.Tag[0] == 0x9F && elem.Tag[1] == 0x34:
			tagFound["9F34"] = true
		}
	}

	for tag, found := range tagFound {
		if !found {
			t.Errorf("expected tag %s in TLVData output", tag)
		}
	}
}

func TestReadCard(t *testing.T) {
	t.Parallel()

	card := NewDefaultCard()
	data := card.TLVData()

	reader := NewCardReader()
	cardData, err := reader.ReadCard(data)
	if err != nil {
		t.Fatalf("ReadCard returned error: %v", err)
	}

	if cardData.PAN != card.PAN() {
		t.Errorf("expected PAN %s, got %s", card.PAN(), cardData.PAN)
	}

	// Expiry should match year and month.
	if cardData.ExpiryDate.Year() != card.ExpiryDate().Year() ||
		cardData.ExpiryDate.Month() != card.ExpiryDate().Month() {
		t.Errorf("expected expiry %v, got %v", card.ExpiryDate(), cardData.ExpiryDate)
	}

	if cardData.CVMResults != card.CVMResults() {
		t.Errorf("expected CVM %v, got %v", card.CVMResults(), cardData.CVMResults)
	}
}

func TestReadCardMissingRequiredTag(t *testing.T) {
	t.Parallel()

	// Build TLV data with only tag 5A (missing 5F24 and 9F34).
	parser := NewTLVParser()
	data, err := parser.Encode([]ports.TLVElement{
		{Tag: []byte{0x5A}, Value: []byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}},
	})
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	reader := NewCardReader()
	_, err = reader.ReadCard(data)
	if err == nil {
		t.Fatal("expected error for missing required tags")
	}

	if !errors.Is(err, ErrInvalidTag) {
		t.Errorf("expected ErrInvalidTag, got: %v", err)
	}
}

func TestReadCardMalformedTLV(t *testing.T) {
	t.Parallel()

	// Malformed: tag byte with multi-byte indicator but no second byte.
	malformed := []byte{0x9F}

	reader := NewCardReader()
	_, err := reader.ReadCard(malformed)
	if err == nil {
		t.Fatal("expected error for malformed TLV data")
	}

	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got: %v", err)
	}
}

func TestPanToBCD(t *testing.T) {
	t.Parallel()

	bcd := panToBCD("4111111111111111")
	expected := []byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	if !bytes.Equal(bcd, expected) {
		t.Errorf("panToBCD: expected %x, got %x", expected, bcd)
	}
}

func TestPanToBCDOddLength(t *testing.T) {
	t.Parallel()

	bcd := panToBCD("12345")
	expected := []byte{0x01, 0x23, 0x45}
	if !bytes.Equal(bcd, expected) {
		t.Errorf("panToBCD odd: expected %x, got %x", expected, bcd)
	}
}

func TestExpiryToBCD(t *testing.T) {
	t.Parallel()

	exp := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	bcd := expiryToBCD(exp)
	// YYMMDD -> 27 03 01 -> {0x27, 0x03, 0x01}
	expected := []byte{0x27, 0x03, 0x01}
	if !bytes.Equal(bcd, expected) {
		t.Errorf("expiryToBCD: expected %x, got %x", expected, bcd)
	}
}

func TestBcdToString(t *testing.T) {
	t.Parallel()

	s := bcdToString([]byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11})
	if s != "4111111111111111" {
		t.Errorf("bcdToString: expected 4111111111111111, got %s", s)
	}
}

func TestBcdToExpiry(t *testing.T) {
	t.Parallel()

	exp, err := bcdToExpiry([]byte{0x27, 0x03, 0x01})
	if err != nil {
		t.Fatalf("bcdToExpiry error: %v", err)
	}

	if exp.Year() != 2027 || exp.Month() != time.March {
		t.Errorf("bcdToExpiry: expected 2027-03, got %v", exp)
	}
}

func TestBcdToExpiryInvalidLength(t *testing.T) {
	t.Parallel()

	_, err := bcdToExpiry([]byte{0x27, 0x03})
	if err == nil {
		t.Error("expected error for invalid BCD expiry length")
	}
}

func TestCardReaderImplementsInterface(t *testing.T) {
	t.Parallel()

	var _ ports.CardReader = (*CardReaderImpl)(nil)
}
