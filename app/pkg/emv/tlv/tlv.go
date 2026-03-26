// Package tlv implements a BER-TLV (Tag-Length-Value) parser and encoder
// for EMV chip card data streams.
//
// It supports single-byte tags (e.g., 5A) and two-byte tags (e.g., 5F24, 9F34)
// with short-form length encoding (< 0x80).
package tlv

import (
	"errors"
	"fmt"
)

// ErrMalformedTLV is returned when a TLV byte stream cannot be decoded.
var ErrMalformedTLV = errors.New("malformed TLV data")

// EMV tag accessors (ISO 8583 / EMV Book 3).
// Functions return fresh slices so callers cannot mutate shared state.

// TagPAN returns tag 5A – Application Primary Account Number.
func TagPAN() []byte { return []byte{0x5A} }

// TagExpiryDate returns tag 5F24 – Application Expiration Date.
func TagExpiryDate() []byte { return []byte{0x5F, 0x24} }

// TagCVMResults returns tag 9F34 – Cardholder Verification Method Results.
func TagCVMResults() []byte { return []byte{0x9F, 0x34} }

// Element represents a single Tag-Length-Value element from a BER-TLV stream.
type Element struct {
	Tag   []byte
	Value []byte
}

// HasTag reports whether the element's tag matches the given tag bytes.
func (e Element) HasTag(tag []byte) bool {
	if len(e.Tag) != len(tag) {
		return false
	}
	for i := range e.Tag {
		if e.Tag[i] != tag[i] {
			return false
		}
	}
	return true
}

// Parser decodes and encodes BER-TLV byte streams.
type Parser interface {
	Parse(data []byte) ([]Element, error)
	Encode(elements []Element) ([]byte, error)
}

// ParserImpl is a BER-TLV parser and encoder that handles single-byte
// and two-byte tags with short-form length encoding (length < 0x80).
type ParserImpl struct{}

var _ Parser = (*ParserImpl)(nil)

// NewParser creates a new ParserImpl ready for use.
func NewParser() *ParserImpl {
	return &ParserImpl{}
}

// Parse decodes a raw BER-TLV byte stream into a slice of Element.
// It supports single-byte tags and two-byte tags (where the low 5 bits of the
// first byte are all 1s). Only short-form lengths (< 0x80) are supported.
// Returns ErrMalformedTLV with offset information when the data is invalid.
func (p *ParserImpl) Parse(data []byte) ([]Element, error) {
	if len(data) == 0 {
		return []Element{}, nil
	}

	var elements []Element
	offset := 0

	for offset < len(data) {
		tagStart := offset
		firstByte := data[offset]
		offset++

		var tag []byte
		if firstByte&0x1F == 0x1F {
			if offset >= len(data) {
				return nil, fmt.Errorf("%w: incomplete multi-byte tag at offset %d", ErrMalformedTLV, tagStart)
			}
			tag = []byte{firstByte, data[offset]}
			offset++
		} else {
			tag = []byte{firstByte}
		}

		if offset >= len(data) {
			return nil, fmt.Errorf("%w: missing length byte at offset %d", ErrMalformedTLV, offset)
		}

		length := int(data[offset])
		offset++

		if length >= 0x80 {
			return nil, fmt.Errorf("%w: unsupported long-form length at offset %d", ErrMalformedTLV, offset-1)
		}

		if offset+length > len(data) {
			return nil, fmt.Errorf("%w: value length %d exceeds available data at offset %d", ErrMalformedTLV, length, offset)
		}

		value := make([]byte, length)
		copy(value, data[offset:offset+length])
		offset += length

		elements = append(elements, Element{Tag: tag, Value: value})
	}

	return elements, nil
}

// Encode serializes a slice of Element back into a BER-TLV byte stream.
func (p *ParserImpl) Encode(elements []Element) ([]byte, error) {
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
