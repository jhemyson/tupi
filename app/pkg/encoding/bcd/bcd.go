// Package bcd provides Binary-Coded Decimal encoding and decoding
// utilities commonly used in EMV chip card data and telecommunications.
package bcd

import (
	"fmt"
	"time"
)

// Decoder converts BCD-encoded bytes into digit strings.
type Decoder interface {
	Decode(data []byte) string
}

// DecoderImpl implements the Decoder interface.
type DecoderImpl struct{}

var _ Decoder = (*DecoderImpl)(nil)

// NewDecoder returns a new DecoderImpl.
func NewDecoder() *DecoderImpl {
	return &DecoderImpl{}
}

// Decode converts BCD-encoded bytes to a string of decimal digits.
// Nibbles equal to 0xF are treated as padding and removed.
func (d *DecoderImpl) Decode(data []byte) string {
	return ToString(data)
}

// ToString converts BCD-encoded bytes to a digit string,
// stripping 0xF padding nibbles.
func ToString(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	buf := make([]byte, 0, len(data)*2)
	for _, b := range data {
		high := b >> 4
		low := b & 0x0F
		if high != 0x0F {
			buf = append(buf, '0'+high)
		}
		if low != 0x0F {
			buf = append(buf, '0'+low)
		}
	}
	return string(buf)
}

// ToRawString converts BCD-encoded bytes to a digit string
// without stripping padding. Each byte produces exactly 2 digits.
func ToRawString(data []byte) string {
	result := make([]byte, len(data)*2)
	for i, b := range data {
		result[i*2] = (b>>4)&0x0F + '0'
		result[i*2+1] = b&0x0F + '0'
	}
	return string(result)
}

// PanToBCD converts a PAN digit string to BCD-encoded bytes.
// If the PAN has an odd number of digits, it is right-padded with 0xF.
func PanToBCD(pan string) []byte {
	padded := len(pan)%2 != 0
	size := (len(pan) + 1) / 2
	result := make([]byte, size)

	for i := 0; i < len(pan)-1; i += 2 {
		high := pan[i] - '0'
		low := pan[i+1] - '0'
		result[i/2] = (high << 4) | low
	}

	if padded {
		last := pan[len(pan)-1] - '0'
		result[size-1] = (last << 4) | 0x0F
	}

	return result
}

// ExpiryToBCD converts a time.Time to 3-byte BCD-encoded YYMMDD.
func ExpiryToBCD(t time.Time) []byte {
	yy := t.Year() % 100
	mm := int(t.Month())
	dd := t.Day()

	return []byte{
		byte((yy/10)<<4 | yy%10),
		byte((mm/10)<<4 | mm%10),
		byte((dd/10)<<4 | dd%10),
	}
}

// ToExpiry converts a 3-byte BCD-encoded YYMMDD value to a time.Time.
// Returns an error if the input is not exactly 3 bytes or contains
// invalid month/day values.
func ToExpiry(data []byte) (time.Time, error) {
	if len(data) != 3 {
		return time.Time{}, fmt.Errorf("expected 3 bytes for BCD expiry, got %d", len(data))
	}

	yy := DecodeByte(data[0])
	mm := DecodeByte(data[1])
	dd := DecodeByte(data[2])

	if mm < 1 || mm > 12 {
		return time.Time{}, fmt.Errorf("invalid month %d", mm)
	}
	if dd < 1 || dd > 31 {
		return time.Time{}, fmt.Errorf("invalid day %d", dd)
	}

	return time.Date(2000+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC), nil
}

// DecodeByte converts a single BCD-encoded byte to an integer.
// For example, 0x26 returns 26.
func DecodeByte(b byte) int {
	return int(b>>4)*10 + int(b&0x0F)
}
