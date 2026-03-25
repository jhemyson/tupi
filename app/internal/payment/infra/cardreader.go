package infra

import (
	"fmt"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

var _ usecase.CardReader = (*CardReaderImpl)(nil)

// CardReaderImpl reads card data from raw TLV-encoded bytes.
type CardReaderImpl struct {
	parser *tlv.ParserImpl
}

// NewCardReader creates a new CardReaderImpl with an internal TLV parser.
func NewCardReader() *CardReaderImpl {
	return &CardReaderImpl{parser: tlv.NewParser()}
}

// ReadCard parses TLV-encoded chip data and extracts PAN (tag 5A),
// expiry date (tag 5F24), and CVM results (tag 9F34).
func (r *CardReaderImpl) ReadCard(tlvData []byte) (*entity.CardData, error) {
	elements, err := r.parser.Parse(tlvData)
	if err != nil {
		return nil, err
	}

	var panValue, expiryValue, cvmValue []byte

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
		return nil, fmt.Errorf("%w: missing tag 5A (PAN)", entity.ErrInvalidTag)
	}
	if expiryValue == nil {
		return nil, fmt.Errorf("%w: missing tag 5F24 (expiry date)", entity.ErrInvalidTag)
	}
	if cvmValue == nil {
		return nil, fmt.Errorf("%w: missing tag 9F34 (CVM results)", entity.ErrInvalidTag)
	}

	pan := bcd.ToString(panValue)

	expiry, err := bcd.ToExpiry(expiryValue)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid expiry data: %v", entity.ErrInvalidTag, err)
	}

	var cvm [3]byte
	if len(cvmValue) < 3 {
		return nil, fmt.Errorf("%w: CVM results must be 3 bytes, got %d", entity.ErrInvalidTag, len(cvmValue))
	}
	copy(cvm[:], cvmValue[:3])

	return &entity.CardData{PAN: pan, ExpiryDate: expiry, CVMResults: cvm}, nil
}

// Card is a helper for generating TLV-encoded card data (used in tests/simulation).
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
		{Tag: []byte{0x5A}, Value: bcd.PanToBCD(c.pan)},
		{Tag: []byte{0x5F, 0x24}, Value: bcd.ExpiryToBCD(c.expiryDate)},
		{Tag: []byte{0x9F, 0x34}, Value: c.cvmResults[:]},
	}
	data, _ := parser.Encode(elements)
	return data
}
