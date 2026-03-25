package tlv

import (
	"bytes"
	"errors"
	"testing"
)

func TestParseSingleByteTag(t *testing.T) {
	t.Parallel()
	data := []byte{0x5A, 0x08, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48}
	parser := NewParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 1 {
		t.Fatalf("expected 1 element, got %d", len(elements))
	}
	if !bytes.Equal(elements[0].Tag, []byte{0x5A}) {
		t.Errorf("expected tag [5A], got %X", elements[0].Tag)
	}
	if !bytes.Equal(elements[0].Value, data[2:]) {
		t.Errorf("expected value %X, got %X", data[2:], elements[0].Value)
	}
}

func TestParseMultiByteTag5F24(t *testing.T) {
	t.Parallel()
	data := []byte{0x5F, 0x24, 0x03, 0x26, 0x12, 0x31}
	parser := NewParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 1 {
		t.Fatalf("expected 1 element, got %d", len(elements))
	}
	if !bytes.Equal(elements[0].Tag, []byte{0x5F, 0x24}) {
		t.Errorf("expected tag [5F24], got %X", elements[0].Tag)
	}
}

func TestParseMultiByteTag9F34(t *testing.T) {
	t.Parallel()
	data := []byte{0x9F, 0x34, 0x03, 0x1F, 0x03, 0x02}
	parser := NewParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 1 {
		t.Fatalf("expected 1 element, got %d", len(elements))
	}
	if !bytes.Equal(elements[0].Tag, []byte{0x9F, 0x34}) {
		t.Errorf("expected tag [9F34], got %X", elements[0].Tag)
	}
}

func TestParseMultipleConcatenated(t *testing.T) {
	t.Parallel()
	data := []byte{0x5A, 0x02, 0x01, 0x02, 0x9F, 0x34, 0x03, 0x0A, 0x0B, 0x0C}
	parser := NewParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(elements))
	}
}

func TestParseEmpty(t *testing.T) {
	t.Parallel()
	parser := NewParser()
	elements, err := parser.Parse([]byte{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(elements))
	}
	elements, err = parser.Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error on nil: %v", err)
	}
	if len(elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(elements))
	}
}

func TestParseMalformedLengthExceedsData(t *testing.T) {
	t.Parallel()
	data := []byte{0x5A, 0x10, 0x01, 0x02}
	parser := NewParser()
	_, err := parser.Parse(data)
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

func TestParseMalformedIncompleteTag(t *testing.T) {
	t.Parallel()
	parser := NewParser()
	_, err := parser.Parse([]byte{0x9F})
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

func TestParseMalformedMissingLength(t *testing.T) {
	t.Parallel()
	parser := NewParser()
	_, err := parser.Parse([]byte{0x5A})
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

func TestRoundtripEncodeParse(t *testing.T) {
	t.Parallel()
	original := []byte{0x5A, 0x02, 0x01, 0x02, 0x5F, 0x24, 0x03, 0x26, 0x12, 0x31, 0x9F, 0x34, 0x03, 0x1F, 0x03, 0x02}
	parser := NewParser()
	elements, err := parser.Parse(original)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	encoded, err := parser.Encode(elements)
	if err != nil {
		t.Fatalf("encode error: %v", err)
	}
	if !bytes.Equal(encoded, original) {
		t.Errorf("roundtrip mismatch:\n  original: %X\n  encoded:  %X", original, encoded)
	}
}

func TestEncodeEmpty(t *testing.T) {
	t.Parallel()
	parser := NewParser()
	encoded, err := parser.Encode(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(encoded) != 0 {
		t.Errorf("expected empty, got %X", encoded)
	}
}

func TestEncodeZeroLengthValue(t *testing.T) {
	t.Parallel()
	parser := NewParser()
	elements := []Element{{Tag: []byte{0x5A}, Value: []byte{}}}
	encoded, err := parser.Encode(elements)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(encoded, []byte{0x5A, 0x00}) {
		t.Errorf("expected [5A00], got %X", encoded)
	}
}

func FuzzTLVParse(f *testing.F) {
	f.Add([]byte{0x5A, 0x02, 0x01, 0x02})
	f.Add([]byte{0x9F, 0x34, 0x03, 0x0A, 0x0B, 0x0C})
	f.Add([]byte{0x9F})
	f.Add([]byte{0x5A})
	f.Add([]byte{})
	f.Add([]byte{0xFF, 0xFF, 0xFF})
	parser := NewParser()
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parser.Parse(data)
	})
}
