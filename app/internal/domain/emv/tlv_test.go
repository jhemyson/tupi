package emv

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jhemyson/emv-processor/internal/ports"
)

func TestParseSingleByteTag(t *testing.T) {
	t.Parallel()

	// Tag 0x5A (PAN), Length 0x08, Value 8 bytes
	data := []byte{0x5A, 0x08, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48}

	parser := NewTLVParser()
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

func TestParseMultiByteTag_5F24(t *testing.T) {
	t.Parallel()

	// Tag 0x5F24 (Application Expiration Date), Length 0x03, Value 3 bytes
	data := []byte{0x5F, 0x24, 0x03, 0x26, 0x12, 0x31}

	parser := NewTLVParser()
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
	if !bytes.Equal(elements[0].Value, []byte{0x26, 0x12, 0x31}) {
		t.Errorf("expected value [261231], got %X", elements[0].Value)
	}
}

func TestParseMultiByteTag_9F34(t *testing.T) {
	t.Parallel()

	// Tag 0x9F34 (CVM Results), Length 0x03, Value 3 bytes
	data := []byte{0x9F, 0x34, 0x03, 0x1F, 0x03, 0x02}

	parser := NewTLVParser()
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
	if !bytes.Equal(elements[0].Value, []byte{0x1F, 0x03, 0x02}) {
		t.Errorf("expected value [1F0302], got %X", elements[0].Value)
	}
}

func TestParseMultipleConcatenatedTLVs(t *testing.T) {
	t.Parallel()

	// Two TLVs concatenated: Tag 5A Len 02 Val [0102] + Tag 9F34 Len 03 Val [0A0B0C]
	data := []byte{
		0x5A, 0x02, 0x01, 0x02,
		0x9F, 0x34, 0x03, 0x0A, 0x0B, 0x0C,
	}

	parser := NewTLVParser()
	elements, err := parser.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(elements))
	}

	if !bytes.Equal(elements[0].Tag, []byte{0x5A}) {
		t.Errorf("element 0: expected tag [5A], got %X", elements[0].Tag)
	}
	if !bytes.Equal(elements[0].Value, []byte{0x01, 0x02}) {
		t.Errorf("element 0: expected value [0102], got %X", elements[0].Value)
	}

	if !bytes.Equal(elements[1].Tag, []byte{0x9F, 0x34}) {
		t.Errorf("element 1: expected tag [9F34], got %X", elements[1].Tag)
	}
	if !bytes.Equal(elements[1].Value, []byte{0x0A, 0x0B, 0x0C}) {
		t.Errorf("element 1: expected value [0A0B0C], got %X", elements[1].Value)
	}
}

func TestParseEmptyInput(t *testing.T) {
	t.Parallel()

	parser := NewTLVParser()

	elements, err := parser.Parse([]byte{})
	if err != nil {
		t.Fatalf("unexpected error on empty input: %v", err)
	}
	if len(elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(elements))
	}

	elements, err = parser.Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error on nil input: %v", err)
	}
	if len(elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(elements))
	}
}

func TestParseMalformedLengthExceedsData(t *testing.T) {
	t.Parallel()

	// Tag 5A, Length 0x10 (16), but only 2 bytes of value follow
	data := []byte{0x5A, 0x10, 0x01, 0x02}

	parser := NewTLVParser()
	_, err := parser.Parse(data)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

func TestParseMalformedIncompleteTag(t *testing.T) {
	t.Parallel()

	// First byte 0x9F indicates multi-byte tag, but no second byte follows
	data := []byte{0x9F}

	parser := NewTLVParser()
	_, err := parser.Parse(data)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

func TestRoundtripEncodeParseIdentity(t *testing.T) {
	t.Parallel()

	original := []byte{
		0x5A, 0x02, 0x01, 0x02,
		0x5F, 0x24, 0x03, 0x26, 0x12, 0x31,
		0x9F, 0x34, 0x03, 0x1F, 0x03, 0x02,
	}

	parser := NewTLVParser()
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

func TestEncodeEmptySlice(t *testing.T) {
	t.Parallel()

	parser := NewTLVParser()
	encoded, err := parser.Encode(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(encoded) != 0 {
		t.Errorf("expected empty output, got %X", encoded)
	}
}

func TestEncodeZeroLengthValue(t *testing.T) {
	t.Parallel()

	parser := NewTLVParser()
	elements := []ports.TLVElement{
		{Tag: []byte{0x5A}, Value: []byte{}},
	}
	encoded, err := parser.Encode(elements)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []byte{0x5A, 0x00}
	if !bytes.Equal(encoded, expected) {
		t.Errorf("expected %X, got %X", expected, encoded)
	}
}

func TestParseMalformedMissingLength(t *testing.T) {
	t.Parallel()

	// Single-byte tag with no length byte following
	data := []byte{0x5A}

	parser := NewTLVParser()
	_, err := parser.Parse(data)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMalformedTLV) {
		t.Errorf("expected ErrMalformedTLV, got %v", err)
	}
}

// FuzzTLVParse ensures the parser never panics on arbitrary input.
func FuzzTLVParse(f *testing.F) {
	// Seed corpus with valid and malformed inputs.
	f.Add([]byte{0x5A, 0x02, 0x01, 0x02})
	f.Add([]byte{0x9F, 0x34, 0x03, 0x0A, 0x0B, 0x0C})
	f.Add([]byte{0x9F})
	f.Add([]byte{0x5A})
	f.Add([]byte{})
	f.Add([]byte{0xFF, 0xFF, 0xFF})

	parser := NewTLVParser()

	f.Fuzz(func(t *testing.T, data []byte) {
		// Must not panic regardless of input.
		_, _ = parser.Parse(data)
	})
}
