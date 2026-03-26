package iso8583

import (
	"bytes"
	"testing"
)

func TestLLVARBCD_EncodePAN16(t *testing.T) {
	t.Parallel()
	pan := "4111111111111111" // 16 digits
	spec := fieldRegistry[2]

	encoded, err := EncodeField(spec, []byte(pan))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Length byte: BCD encoding of 16 → 0x16
	if encoded[0] != 0x16 {
		t.Errorf("length byte = 0x%02X, want 0x16", encoded[0])
	}

	// 16 digits → 8 bytes BCD value
	if len(encoded) != 1+8 {
		t.Errorf("encoded length = %d, want 9", len(encoded))
	}
}

func TestLLVARBCD_EncodePAN13(t *testing.T) {
	t.Parallel()
	pan := "4111111111111" // 13 digits (odd)
	spec := fieldRegistry[2]

	encoded, err := EncodeField(spec, []byte(pan))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Length byte: BCD encoding of 13 → 0x13
	if encoded[0] != 0x13 {
		t.Errorf("length byte = 0x%02X, want 0x13", encoded[0])
	}

	// 13 digits → ceil(13/2) = 7 bytes BCD value
	if len(encoded) != 1+7 {
		t.Errorf("encoded length = %d, want 8", len(encoded))
	}

	// Last nibble should be 0xF (padding)
	lastByte := encoded[len(encoded)-1]
	if lastByte&0x0F != 0x0F {
		t.Errorf("last nibble = 0x%X, want 0xF (padding)", lastByte&0x0F)
	}
}

func TestLLVARBCD_RoundTrip(t *testing.T) {
	t.Parallel()
	pans := []string{
		"4111111111111111",
		"4111111111111",
		"5500000000000004",
		"37000000000000",
	}

	spec := fieldRegistry[2]

	for _, pan := range pans {
		t.Run(pan, func(t *testing.T) {
			encoded, err := EncodeField(spec, []byte(pan))
			if err != nil {
				t.Fatalf("encode: %v", err)
			}

			decoded, n, err := DecodeField(spec, encoded)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}

			if n != len(encoded) {
				t.Errorf("bytes consumed = %d, want %d", n, len(encoded))
			}

			if string(decoded) != pan {
				t.Errorf("round-trip got %q, want %q", string(decoded), pan)
			}
		})
	}
}

func TestFixedNumeric_Encode(t *testing.T) {
	t.Parallel()
	spec := FieldSpec{Number: 3, Type: FixedNumeric, MaxLen: 6}

	encoded, err := EncodeField(spec, []byte("000001"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []byte("000001")
	if !bytes.Equal(encoded, want) {
		t.Errorf("encoded = %q, want %q", encoded, want)
	}
}

func TestFixedAlpha_Encode2(t *testing.T) {
	t.Parallel()
	spec := FieldSpec{Number: 39, Type: FixedAlpha, MaxLen: 2}

	encoded, err := EncodeField(spec, []byte("00"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []byte("00")
	if !bytes.Equal(encoded, want) {
		t.Errorf("encoded = %q, want %q", encoded, want)
	}
}

func TestFixedAlpha_EncodePadded(t *testing.T) {
	t.Parallel()
	spec := FieldSpec{Number: 38, Type: FixedAlpha, MaxLen: 6}

	encoded, err := EncodeField(spec, []byte("AB"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []byte("AB    ")
	if !bytes.Equal(encoded, want) {
		t.Errorf("encoded = %q, want %q", encoded, want)
	}
}

func TestLLVARAlpha_RoundTrip(t *testing.T) {
	t.Parallel()

	spec := fieldRegistry[63]
	value := []byte("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")

	encoded, err := EncodeField(spec, value)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	decoded, n, err := DecodeField(spec, encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if n != len(encoded) {
		t.Errorf("bytes consumed = %d, want %d", n, len(encoded))
	}
	if !bytes.Equal(decoded, value) {
		t.Errorf("decoded = %q, want %q", decoded, value)
	}
}
