package bcd

import (
	"bytes"
	"testing"
	"time"
)

func TestToString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "full PAN", data: []byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}, want: "4111111111111111"},
		{name: "trailing F padding", data: []byte{0x12, 0x3F}, want: "123"},
		{name: "leading F padding", data: []byte{0xF1, 0x23}, want: "123"},
		{name: "zero byte", data: []byte{0x00}, want: "00"},
		{name: "empty", data: []byte{}, want: ""},
		{name: "nil", data: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ToString(tt.data); got != tt.want {
				t.Errorf("ToString(%X) = %q, want %q", tt.data, got, tt.want)
			}
		})
	}
}

func TestDecoderDecode(t *testing.T) {
	t.Parallel()
	d := NewDecoder()
	if got := d.Decode([]byte{0x41, 0x11}); got != "4111" {
		t.Errorf("Decode([4111]) = %q, want %q", got, "4111")
	}
}

func TestPanToBCD(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		pan  string
		want []byte
	}{
		{name: "16 digit", pan: "4111111111111111", want: []byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}},
		{name: "13 digit", pan: "1234567890123", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x3F}},
		{name: "15 digit", pan: "123456789012345", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34, 0x5F}},
		{name: "17 digit", pan: "12345678901234567", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34, 0x56, 0x7F}},
		{name: "19 digit", pan: "1234567890123456789", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34, 0x56, 0x78, 0x9F}},
		{name: "14 digit even", pan: "12345678901234", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34}},
		{name: "18 digit even", pan: "123456789012345678", want: []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34, 0x56, 0x78}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := PanToBCD(tt.pan); !bytes.Equal(got, tt.want) {
				t.Errorf("PanToBCD(%q) = %X, want %X", tt.pan, got, tt.want)
			}
		})
	}
}

func TestExpiryToBCD(t *testing.T) {
	t.Parallel()
	dt := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
	got := ExpiryToBCD(dt)
	want := []byte{0x26, 0x06, 0x30}
	if !bytes.Equal(got, want) {
		t.Errorf("ExpiryToBCD = %X, want %X", got, want)
	}
}

func TestToExpiry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{name: "valid", data: []byte{0x26, 0x06, 0x30}, wantErr: false},
		{name: "invalid length", data: []byte{0x26, 0x06}, wantErr: true},
		{name: "invalid month 0", data: []byte{0x26, 0x00, 0x15}, wantErr: true},
		{name: "invalid month 13", data: []byte{0x26, 0x13, 0x15}, wantErr: true},
		{name: "invalid day 0", data: []byte{0x26, 0x06, 0x00}, wantErr: true},
		{name: "invalid day 32", data: []byte{0x26, 0x06, 0x32}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := ToExpiry(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToExpiry(%X) error = %v, wantErr %v", tt.data, err, tt.wantErr)
			}
		})
	}
}

func TestDecodeByte(t *testing.T) {
	t.Parallel()
	if got := DecodeByte(0x26); got != 26 {
		t.Errorf("DecodeByte(0x26) = %d, want 26", got)
	}
	if got := DecodeByte(0x00); got != 0 {
		t.Errorf("DecodeByte(0x00) = %d, want 0", got)
	}
}

func TestToRawString(t *testing.T) {
	t.Parallel()
	got := ToRawString([]byte{0x41, 0x11})
	if got != "4111" {
		t.Errorf("ToRawString = %q, want %q", got, "4111")
	}
}

func TestRoundtripPanBCD(t *testing.T) {
	t.Parallel()

	pans := []string{
		"1234567890123",       // 13 digits
		"12345678901234",      // 14 digits
		"123456789012345",     // 15 digits
		"4111111111111111",    // 16 digits
		"12345678901234567",   // 17 digits
		"123456789012345678",  // 18 digits
		"1234567890123456789", // 19 digits
	}

	for _, pan := range pans {
		t.Run(pan, func(t *testing.T) {
			t.Parallel()
			encoded := PanToBCD(pan)
			decoded := ToString(encoded)
			if decoded != pan {
				t.Errorf("roundtrip failed: %q → %X → %q", pan, encoded, decoded)
			}
		})
	}
}
