package iso8583

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestRoundTrip_Request(t *testing.T) {
	t.Parallel()
	msg := &Message{
		MTI: "0100",
		Fields: map[int][]byte{
			2:  []byte("4111111111111111"),
			3:  []byte("000000"),
			4:  []byte("000000012345"),
			11: []byte("000001"),
			12: []byte("143052"),
			13: []byte("0325"),
			49: []byte("986"),
			63: []byte("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"),
		},
	}

	data, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.MTI != msg.MTI {
		t.Errorf("MTI = %q, want %q", got.MTI, msg.MTI)
	}

	for fieldNum, wantVal := range msg.Fields {
		gotVal, ok := got.Fields[fieldNum]
		if !ok {
			t.Errorf("field %d missing", fieldNum)
			continue
		}
		if string(gotVal) != string(wantVal) {
			t.Errorf("field %d = %q, want %q", fieldNum, gotVal, wantVal)
		}
	}

	if len(got.Fields) != len(msg.Fields) {
		t.Errorf("field count = %d, want %d", len(got.Fields), len(msg.Fields))
	}
}

func TestRoundTrip_Response(t *testing.T) {
	t.Parallel()
	msg := &Message{
		MTI: "0110",
		Fields: map[int][]byte{
			38: []byte("ABC123"),
			39: []byte("00"),
		},
	}

	data, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.MTI != msg.MTI {
		t.Errorf("MTI = %q, want %q", got.MTI, msg.MTI)
	}

	if string(got.Fields[38]) != "ABC123" {
		t.Errorf("field 38 = %q, want %q", got.Fields[38], "ABC123")
	}
	if string(got.Fields[39]) != "00" {
		t.Errorf("field 39 = %q, want %q", got.Fields[39], "00")
	}
}

func TestUnmarshal_TruncatedData(t *testing.T) {
	t.Parallel()
	// Only 5 bytes — not enough for MTI (4) + bitmap (8)
	_, err := Unmarshal([]byte("0100X"))
	if err == nil {
		t.Fatal("expected error for truncated data")
	}
}

func TestBitmapBitOrdering(t *testing.T) {
	t.Parallel()
	// Field 2 set → bit 2 from left in the 64-bit bitmap
	msg := &Message{
		MTI: "0100",
		Fields: map[int][]byte{
			2: []byte("4111111111111111"),
		},
	}

	data, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// Bitmap is bytes 4..11 (after 4-byte MTI)
	bitmap := binary.BigEndian.Uint64(data[4:12])

	// Bit 2: second bit from MSB → mask 1 << 62
	bit2Mask := uint64(1) << 62
	if bitmap&bit2Mask == 0 {
		t.Errorf("bit 2 not set in bitmap: 0x%016X", bitmap)
	}
}

func TestGoldenVector(t *testing.T) {
	t.Parallel()

	// Hand-craft a message: MTI "0100", field 3 = "000000", field 39 = "00"
	// Field 3: bit 3 → mask 1<<61
	// Field 39: bit 39 → mask 1<<25
	var bitmap uint64
	bitmap |= 1 << 61 // field 3
	bitmap |= 1 << 25 // field 39

	var expected []byte
	expected = append(expected, []byte("0100")...) // MTI
	bitmapBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(bitmapBytes, bitmap)
	expected = append(expected, bitmapBytes...)      // bitmap
	expected = append(expected, []byte("000000")...) // field 3: FixedNumeric MaxLen 6
	expected = append(expected, []byte("00")...)     // field 39: FixedAlpha MaxLen 2

	msg := &Message{
		MTI: "0100",
		Fields: map[int][]byte{
			3:  []byte("000000"),
			39: []byte("00"),
		},
	}

	got, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if !bytes.Equal(got, expected) {
		t.Errorf("marshal output mismatch\ngot:  %X\nwant: %X", got, expected)
	}
}
