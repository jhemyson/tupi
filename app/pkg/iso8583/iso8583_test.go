package iso8583

import (
	"encoding/binary"
	"testing"
)

func TestNewAuthRequest(t *testing.T) {
	t.Parallel()
	msg, err := NewAuthRequest("4111111111111111", 12345, "BRL", "000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if msg.MTI != "0100" {
		t.Errorf("MTI = %q, want %q", msg.MTI, "0100")
	}

	if string(msg.Fields[2]) != "4111111111111111" {
		t.Errorf("field 2 = %q, want PAN", msg.Fields[2])
	}

	if string(msg.Fields[3]) != "000000" {
		t.Errorf("field 3 = %q, want %q", msg.Fields[3], "000000")
	}

	if string(msg.Fields[4]) != "000000012345" {
		t.Errorf("field 4 = %q, want %q", msg.Fields[4], "000000012345")
	}

	if string(msg.Fields[11]) != "000001" {
		t.Errorf("field 11 = %q, want %q", msg.Fields[11], "000001")
	}

	if string(msg.Fields[49]) != "986" {
		t.Errorf("field 49 = %q, want %q", msg.Fields[49], "986")
	}

	// Fields 12 and 13 should be present (time/date)
	if _, ok := msg.Fields[12]; !ok {
		t.Error("field 12 (time) missing")
	}
	if _, ok := msg.Fields[13]; !ok {
		t.Error("field 13 (date) missing")
	}
}

func TestParseAuthResponse(t *testing.T) {
	t.Parallel()

	// Build a valid 0110 response with fields 38 and 39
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

	responseCode, authCode, err := ParseAuthResponse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if responseCode != "00" {
		t.Errorf("responseCode = %q, want %q", responseCode, "00")
	}
	if authCode != "ABC123" {
		t.Errorf("authCode = %q, want %q", authCode, "ABC123")
	}
}

func TestParseAuthResponse_WrongMTI(t *testing.T) {
	t.Parallel()

	// Build a message with wrong MTI
	var buf []byte
	buf = append(buf, []byte("0100")...)
	bitmap := make([]byte, 8)
	binary.BigEndian.PutUint64(bitmap, 0)
	buf = append(buf, bitmap...)

	_, _, err := ParseAuthResponse(buf)
	if err == nil {
		t.Fatal("expected error for wrong MTI")
	}
}

func TestCurrencyToNumeric_BRL(t *testing.T) {
	t.Parallel()
	code, err := CurrencyToNumeric("BRL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != "986" {
		t.Errorf("code = %q, want %q", code, "986")
	}
}

func TestCurrencyToNumeric_Unknown(t *testing.T) {
	t.Parallel()
	_, err := CurrencyToNumeric("XXX")
	if err == nil {
		t.Fatal("expected error for unknown currency")
	}
}
