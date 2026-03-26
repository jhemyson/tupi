package emv

import (
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

// ExtractPAN parses TLV data and extracts the PAN from tag 5A.
func ExtractPAN(tlvData []byte) (string, error) {
	parser := tlv.NewParser()
	elements, err := parser.Parse(tlvData)
	if err != nil {
		return "", fmt.Errorf("parse TLV: %w", err)
	}

	for _, elem := range elements {
		if elem.HasTag(tlv.TagPAN()) {
			return bcd.ToString(elem.Value), nil
		}
	}

	return "", fmt.Errorf("%w: missing tag 5A (PAN)", entity.ErrInvalidTag)
}

// Card is a helper for generating TLV-encoded card data used in tests and scenarios.
type Card struct {
	pan        string
	expiryDate time.Time
	cvmResults [3]byte
}

// NewDefaultCard creates a Card with Visa test PAN, 1-year expiry, default CVM.
func NewDefaultCard() *Card {
	return &Card{
		pan:        "4111111111111111",
		expiryDate: time.Now().AddDate(1, 0, 0),
		cvmResults: [3]byte{0x1F, 0x03, 0x02},
	}
}

// NewCard creates a Card with custom data.
func NewCard(pan string, expiryDate time.Time, cvmResults [3]byte) *Card {
	return &Card{pan: pan, expiryDate: expiryDate, cvmResults: cvmResults}
}

// PAN returns the card's PAN.
func (c *Card) PAN() string { return c.pan }

// ExpiryDate returns the card's expiry date.
func (c *Card) ExpiryDate() time.Time { return c.expiryDate }

// CVMResults returns the card's CVM results.
func (c *Card) CVMResults() [3]byte { return c.cvmResults }

// TLVData encodes the card to BER-TLV bytes with tags 5A, 5F24, 9F34.
func (c *Card) TLVData() []byte {
	parser := tlv.NewParser()
	elements := []tlv.Element{
		{Tag: tlv.TagPAN(), Value: bcd.PanToBCD(c.pan)},
		{Tag: tlv.TagExpiryDate(), Value: bcd.ExpiryToBCD(c.expiryDate)},
		{Tag: tlv.TagCVMResults(), Value: c.cvmResults[:]},
	}
	data, _ := parser.Encode(elements)
	return data
}
