package emv

import (
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Card represents an EMV chip card with its core data elements.
// Fields are unexported to enforce immutability after construction.
type Card struct {
	pan        string
	expiryDate time.Time
	cvmResults [3]byte
}

// NewDefaultCard creates a Card pre-loaded with a standard Visa test PAN
// (4111111111111111), an expiry date one year from now, and default CVM
// results of [0x1F, 0x03, 0x02].
func NewDefaultCard() *Card {
	return &Card{
		pan:        "4111111111111111",
		expiryDate: time.Now().AddDate(1, 0, 0),
		cvmResults: [3]byte{0x1F, 0x03, 0x02},
	}
}

// NewCard creates a Card with the given PAN, expiry date, and CVM results.
func NewCard(pan string, expiryDate time.Time, cvmResults [3]byte) *Card {
	return &Card{
		pan:        pan,
		expiryDate: expiryDate,
		cvmResults: cvmResults,
	}
}

// PAN returns the card's Primary Account Number.
func (c *Card) PAN() string {
	return c.pan
}

// ExpiryDate returns the card's expiration date.
func (c *Card) ExpiryDate() time.Time {
	return c.expiryDate
}

// CVMResults returns the card's Cardholder Verification Method results.
func (c *Card) CVMResults() [3]byte {
	return c.cvmResults
}

// TLVData encodes the card's data into a BER-TLV byte stream containing
// tags 5A (PAN), 5F24 (expiry date), and 9F34 (CVM results).
func (c *Card) TLVData() []byte {
	parser := NewTLVParser()

	elements := []ports.TLVElement{
		{Tag: []byte{0x5A}, Value: panToBCD(c.pan)},
		{Tag: []byte{0x5F, 0x24}, Value: expiryToBCD(c.expiryDate)},
		{Tag: []byte{0x9F, 0x34}, Value: c.cvmResults[:]},
	}

	data, _ := parser.Encode(elements)
	return data
}

// panToBCD converts a PAN string to BCD-encoded bytes.
// If the PAN has an odd number of digits, it is left-padded with a zero.
func panToBCD(pan string) []byte {
	if len(pan)%2 != 0 {
		pan = "0" + pan
	}

	result := make([]byte, len(pan)/2)
	for i := 0; i < len(pan); i += 2 {
		high := pan[i] - '0'
		low := pan[i+1] - '0'
		result[i/2] = (high << 4) | low
	}

	return result
}

// expiryToBCD converts a time.Time expiry date to 3-byte BCD as YYMMDD.
func expiryToBCD(t time.Time) []byte {
	yy := t.Year() % 100
	mm := int(t.Month())
	dd := t.Day()

	return []byte{
		byte((yy/10)<<4 | yy%10),
		byte((mm/10)<<4 | mm%10),
		byte((dd/10)<<4 | dd%10),
	}
}

// bcdToString converts BCD-encoded bytes to a decimal digit string.
func bcdToString(data []byte) string {
	result := make([]byte, len(data)*2)
	for i, b := range data {
		result[i*2] = (b>>4)&0x0F + '0'
		result[i*2+1] = b&0x0F + '0'
	}
	return string(result)
}

// bcdToExpiry converts a 3-byte BCD-encoded YYMMDD value to a time.Time.
// Returns an error if the input is not exactly 3 bytes.
func bcdToExpiry(data []byte) (time.Time, error) {
	if len(data) != 3 {
		return time.Time{}, fmt.Errorf("expected 3 bytes for BCD expiry, got %d", len(data))
	}

	yy := int(data[0]>>4)*10 + int(data[0]&0x0F)
	mm := int(data[1]>>4)*10 + int(data[1]&0x0F)
	dd := int(data[2]>>4)*10 + int(data[2]&0x0F)

	year := 2000 + yy

	return time.Date(year, time.Month(mm), dd, 0, 0, 0, 0, time.UTC), nil
}

// Compile-time check that CardReaderImpl satisfies the CardReader interface.
var _ ports.CardReader = (*CardReaderImpl)(nil)

// CardReaderImpl reads card data from raw TLV-encoded bytes.
type CardReaderImpl struct {
	parser *TLVParserImpl
}

// NewCardReader creates a new CardReaderImpl with an internal TLV parser.
func NewCardReader() *CardReaderImpl {
	return &CardReaderImpl{
		parser: NewTLVParser(),
	}
}

// ReadCard parses TLV-encoded chip data and extracts the PAN (tag 5A),
// expiry date (tag 5F24), and CVM results (tag 9F34). Returns ErrInvalidTag
// if any required tag is missing, or ErrMalformedTLV if the data cannot be parsed.
func (r *CardReaderImpl) ReadCard(tlvData []byte) (*ports.CardData, error) {
	elements, err := r.parser.Parse(tlvData)
	if err != nil {
		return nil, err
	}

	var (
		panValue    []byte
		expiryValue []byte
		cvmValue    []byte
	)

	for _, elem := range elements {
		switch {
		case len(elem.Tag) == 1 && elem.Tag[0] == 0x5A:
			panValue = elem.Value
		case len(elem.Tag) == 2 && elem.Tag[0] == 0x5F && elem.Tag[1] == 0x24:
			expiryValue = elem.Value
		case len(elem.Tag) == 2 && elem.Tag[0] == 0x9F && elem.Tag[1] == 0x34:
			cvmValue = elem.Value
		}
	}

	if panValue == nil {
		return nil, fmt.Errorf("%w: missing tag 5A (PAN)", ErrInvalidTag)
	}
	if expiryValue == nil {
		return nil, fmt.Errorf("%w: missing tag 5F24 (expiry date)", ErrInvalidTag)
	}
	if cvmValue == nil {
		return nil, fmt.Errorf("%w: missing tag 9F34 (CVM results)", ErrInvalidTag)
	}

	pan := bcdToString(panValue)

	expiry, err := bcdToExpiry(expiryValue)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid expiry data: %v", ErrInvalidTag, err)
	}

	var cvm [3]byte
	if len(cvmValue) < 3 {
		return nil, fmt.Errorf("%w: CVM results must be 3 bytes, got %d", ErrInvalidTag, len(cvmValue))
	}
	copy(cvm[:], cvmValue[:3])

	return &ports.CardData{
		PAN:        pan,
		ExpiryDate: expiry,
		CVMResults: cvm,
	}, nil
}
