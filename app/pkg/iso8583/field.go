// Package iso8583 provides ISO 8583 message marshalling/unmarshalling
// with field encoding for payment transaction processing.
package iso8583

import (
	"fmt"
	"strings"

	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

// FieldType defines the encoding type for an ISO 8583 field.
type FieldType int

const (
	// FixedNumeric is a fixed-length numeric field, left-padded with "0".
	FixedNumeric FieldType = iota
	// LLVAR_BCD is a variable-length BCD-encoded field with a 1-byte BCD length prefix.
	LLVAR_BCD
	// FixedAlpha is a fixed-length alphanumeric field, right-padded with spaces.
	FixedAlpha
	// LLVAR_Alpha is a variable-length alphanumeric field with a 1-byte BCD length prefix.
	LLVAR_Alpha
)

// FieldSpec describes the encoding specification for a single ISO 8583 field.
type FieldSpec struct {
	Number int
	Type   FieldType
	MaxLen int
}

// fieldRegistry maps field numbers to their specifications.
var fieldRegistry = map[int]FieldSpec{
	2:  {Number: 2, Type: LLVAR_BCD, MaxLen: 19},
	3:  {Number: 3, Type: FixedNumeric, MaxLen: 6},
	4:  {Number: 4, Type: FixedNumeric, MaxLen: 12},
	11: {Number: 11, Type: FixedNumeric, MaxLen: 6},
	12: {Number: 12, Type: FixedNumeric, MaxLen: 6},
	13: {Number: 13, Type: FixedNumeric, MaxLen: 4},
	38: {Number: 38, Type: FixedAlpha, MaxLen: 6},
	39: {Number: 39, Type: FixedAlpha, MaxLen: 2},
	49: {Number: 49, Type: FixedNumeric, MaxLen: 3},
	63: {Number: 63, Type: LLVAR_Alpha, MaxLen: 99},
}

// LookupField returns the specification for the given field number
// and a boolean indicating whether it was found.
func LookupField(number int) (FieldSpec, bool) {
	spec, ok := fieldRegistry[number]
	return spec, ok
}

// EncodeField encodes a field value according to its spec.
// For LLVAR_BCD, value is the PAN digit string.
// For FixedNumeric, value is the numeric string.
// For FixedAlpha, value is the alphanumeric string.
func EncodeField(spec FieldSpec, value []byte) ([]byte, error) {
	switch spec.Type {
	case LLVAR_BCD:
		return encodeLLVARBCD(spec, value)
	case FixedNumeric:
		return encodeFixedNumeric(spec, value)
	case FixedAlpha:
		return encodeFixedAlpha(spec, value)
	case LLVAR_Alpha:
		return encodeLLVARAlpha(spec, value)
	default:
		return nil, fmt.Errorf("unknown field type %d", spec.Type)
	}
}

// DecodeField decodes a field from data according to its spec.
// Returns the decoded value, the number of bytes consumed, and any error.
func DecodeField(spec FieldSpec, data []byte) ([]byte, int, error) {
	switch spec.Type {
	case LLVAR_BCD:
		return decodeLLVARBCD(spec, data)
	case FixedNumeric:
		return decodeFixedNumeric(spec, data)
	case FixedAlpha:
		return decodeFixedAlpha(spec, data)
	case LLVAR_Alpha:
		return decodeLLVARAlpha(spec, data)
	default:
		return nil, 0, fmt.Errorf("unknown field type %d", spec.Type)
	}
}

func encodeLLVARBCD(spec FieldSpec, value []byte) ([]byte, error) {
	pan := string(value)
	digitCount := len(pan)

	if digitCount > spec.MaxLen {
		return nil, fmt.Errorf("LLVAR_BCD field %d: value length %d exceeds max %d", spec.Number, digitCount, spec.MaxLen)
	}

	for _, c := range pan {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("LLVAR_BCD field %d: non-digit character %q in value", spec.Number, c)
		}
	}

	// Length byte: BCD encoding of digit count.
	// E.g., 16 digits → 0x16, 13 digits → 0x13.
	lenByte := byte((digitCount/10)<<4 | (digitCount % 10))

	bcdValue := bcd.PanToBCD(pan)

	result := make([]byte, 1+len(bcdValue))
	result[0] = lenByte
	copy(result[1:], bcdValue)
	return result, nil
}

func decodeLLVARBCD(_ FieldSpec, data []byte) ([]byte, int, error) {
	if len(data) < 1 {
		return nil, 0, fmt.Errorf("LLVAR_BCD: no length byte")
	}

	digitCount := bcd.DecodeByte(data[0])
	byteCount := (digitCount + 1) / 2

	if len(data) < 1+byteCount {
		return nil, 0, fmt.Errorf("LLVAR_BCD: need %d bytes, have %d", 1+byteCount, len(data))
	}

	pan := bcd.ToString(data[1 : 1+byteCount])

	// Ensure we return exactly digitCount digits (ToString strips 0xF padding).
	if len(pan) > digitCount {
		pan = pan[:digitCount]
	}

	return []byte(pan), 1 + byteCount, nil
}

func encodeFixedNumeric(spec FieldSpec, value []byte) ([]byte, error) {
	s := string(value)
	if len(s) > spec.MaxLen {
		return nil, fmt.Errorf("FixedNumeric field %d: value length %d exceeds max %d", spec.Number, len(s), spec.MaxLen)
	}
	if len(s) < spec.MaxLen {
		s = strings.Repeat("0", spec.MaxLen-len(s)) + s
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("FixedNumeric field %d: non-digit character %q in value", spec.Number, c)
		}
	}
	return []byte(s), nil
}

func decodeFixedNumeric(spec FieldSpec, data []byte) ([]byte, int, error) {
	if len(data) < spec.MaxLen {
		return nil, 0, fmt.Errorf("FixedNumeric field %d: need %d bytes, have %d", spec.Number, spec.MaxLen, len(data))
	}
	return data[:spec.MaxLen], spec.MaxLen, nil
}

func encodeFixedAlpha(spec FieldSpec, value []byte) ([]byte, error) {
	s := string(value)
	if len(s) > spec.MaxLen {
		return nil, fmt.Errorf("FixedAlpha field %d: value length %d exceeds max %d", spec.Number, len(s), spec.MaxLen)
	}
	if len(s) < spec.MaxLen {
		s = s + strings.Repeat(" ", spec.MaxLen-len(s))
	}
	return []byte(s), nil
}

func decodeFixedAlpha(spec FieldSpec, data []byte) ([]byte, int, error) {
	if len(data) < spec.MaxLen {
		return nil, 0, fmt.Errorf("FixedAlpha field %d: need %d bytes, have %d", spec.Number, spec.MaxLen, len(data))
	}
	val := strings.TrimRight(string(data[:spec.MaxLen]), " ")
	return []byte(val), spec.MaxLen, nil
}

func encodeLLVARAlpha(spec FieldSpec, value []byte) ([]byte, error) {
	if len(value) > spec.MaxLen {
		return nil, fmt.Errorf("LLVAR_Alpha field %d: value length %d exceeds max %d", spec.Number, len(value), spec.MaxLen)
	}

	lengthByte := byte((len(value)/10)<<4 | (len(value) % 10))
	encoded := make([]byte, 1+len(value))
	encoded[0] = lengthByte
	copy(encoded[1:], value)
	return encoded, nil
}

func decodeLLVARAlpha(_ FieldSpec, data []byte) ([]byte, int, error) {
	if len(data) < 1 {
		return nil, 0, fmt.Errorf("LLVAR_Alpha: no length byte")
	}

	length := bcd.DecodeByte(data[0])
	if len(data) < 1+length {
		return nil, 0, fmt.Errorf("LLVAR_Alpha: need %d bytes, have %d", 1+length, len(data))
	}

	value := make([]byte, length)
	copy(value, data[1:1+length])
	return value, 1 + length, nil
}
