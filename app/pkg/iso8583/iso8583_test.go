package iso8583

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestNewCodec(t *testing.T) {
	t.Parallel()
	codec := NewCodec()
	if codec == nil {
		t.Fatal("NewCodec returned nil")
	}
}

func TestNewAuthRequest(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 25, 14, 30, 52, 0, time.UTC)
	msg, err := NewAuthRequest("4111111111111111", 12345, "BRL", "000001", now)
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

	if string(msg.Fields[12]) != "143052" {
		t.Errorf("field 12 = %q, want %q", msg.Fields[12], "143052")
	}
	if string(msg.Fields[13]) != "0325" {
		t.Errorf("field 13 = %q, want %q", msg.Fields[13], "0325")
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

func TestParseAuthResponse_MissingField38(t *testing.T) {
	t.Parallel()

	// Build a valid 0110 response with only field 39 (missing field 38)
	msg := &Message{
		MTI: "0110",
		Fields: map[int][]byte{
			39: []byte("00"),
		},
	}

	data, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	_, _, err = ParseAuthResponse(data)
	if err == nil {
		t.Fatal("expected error for missing field 38")
	}
}

func TestParseAuthResponse_MissingField39(t *testing.T) {
	t.Parallel()

	// Build a valid 0110 response with only field 38 (missing field 39)
	msg := &Message{
		MTI: "0110",
		Fields: map[int][]byte{
			38: []byte("ABC123"),
		},
	}

	data, err := Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	_, _, err = ParseAuthResponse(data)
	if err == nil {
		t.Fatal("expected error for missing field 39")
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
