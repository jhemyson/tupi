package emv

import (
	"fmt"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that TLVParserImpl satisfies the TLVParser interface.
var _ ports.TLVParser = (*TLVParserImpl)(nil)

// TLVParserImpl is a BER-TLV parser and encoder that handles single-byte
// and two-byte tags with short-form length encoding (length < 0x80).
type TLVParserImpl struct{}

// NewTLVParser creates a new TLVParserImpl ready for use.
func NewTLVParser() *TLVParserImpl {
	return &TLVParserImpl{}
}

// Parse decodes a raw BER-TLV byte stream into a slice of TLVElement.
// It supports single-byte tags and two-byte tags (where the low 5 bits of the
// first byte are all 1s). Only short-form lengths (< 0x80) are supported.
// Returns ErrMalformedTLV with offset information when the data is invalid.
func (p *TLVParserImpl) Parse(data []byte) ([]ports.TLVElement, error) {
	if len(data) == 0 {
		return []ports.TLVElement{}, nil
	}

	var elements []ports.TLVElement
	offset := 0

	for offset < len(data) {
		tagStart := offset

		// Read first tag byte.
		firstByte := data[offset]
		offset++

		var tag []byte

		// If the low 5 bits are all 1s (0x1F mask), the tag is multi-byte.
		if firstByte&0x1F == 0x1F {
			if offset >= len(data) {
				return nil, fmt.Errorf("%w: incomplete multi-byte tag at offset %d", ErrMalformedTLV, tagStart)
			}
			tag = []byte{firstByte, data[offset]}
			offset++
		} else {
			tag = []byte{firstByte}
		}

		// Read length byte.
		if offset >= len(data) {
			return nil, fmt.Errorf("%w: missing length byte at offset %d", ErrMalformedTLV, offset)
		}

		length := int(data[offset])
		offset++

		// Only short-form length is supported (< 0x80).
		if length >= 0x80 {
			return nil, fmt.Errorf("%w: unsupported long-form length at offset %d", ErrMalformedTLV, offset-1)
		}

		// Verify enough data remains for the value.
		if offset+length > len(data) {
			return nil, fmt.Errorf("%w: value length %d exceeds available data at offset %d", ErrMalformedTLV, length, offset)
		}

		value := make([]byte, length)
		copy(value, data[offset:offset+length])
		offset += length

		elements = append(elements, ports.TLVElement{
			Tag:   tag,
			Value: value,
		})
	}

	return elements, nil
}

// Encode serializes a slice of TLVElement back into a BER-TLV byte stream.
// Each element is written as Tag || Length || Value, where length is a single
// byte (short-form). Returns an empty byte slice for nil or empty input.
func (p *TLVParserImpl) Encode(elements []ports.TLVElement) ([]byte, error) {
	if len(elements) == 0 {
		return []byte{}, nil
	}

	var result []byte

	for _, elem := range elements {
		result = append(result, elem.Tag...)
		result = append(result, byte(len(elem.Value)))
		result = append(result, elem.Value...)
	}

	return result, nil
}
