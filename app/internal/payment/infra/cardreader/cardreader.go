// Package cardreader reads card data from raw TLV-encoded bytes.
package cardreader

import (
	"fmt"

	paymentemv "github.com/jhemyson/emv-processor/internal/payment/emv"
	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

var _ usecase.CardReader = (*Reader)(nil)

// Reader reads card data from raw TLV-encoded bytes.
type Reader struct {
	parser *tlv.ParserImpl
}

// NewReader creates a new Reader with an internal TLV parser.
func NewReader() *Reader {
	return &Reader{parser: tlv.NewParser()}
}

// ReadCard parses TLV-encoded chip data and extracts PAN (tag 5A),
// expiry date (tag 5F24), and CVM results (tag 9F34).
func (r *Reader) ReadCard(tlvData []byte) (*entity.CardData, error) {
	// Reuse ExtractPAN for tag 5A to avoid duplicating TLV extraction logic.
	pan, err := paymentemv.ExtractPAN(tlvData)
	if err != nil {
		return nil, err
	}

	elements, err := r.parser.Parse(tlvData)
	if err != nil {
		return nil, err
	}

	var expiryValue, cvmValue []byte

	for _, elem := range elements {
		switch {
		case elem.HasTag(tlv.TagExpiryDate()):
			expiryValue = elem.Value
		case elem.HasTag(tlv.TagCVMResults()):
			cvmValue = elem.Value
		}
	}

	if expiryValue == nil {
		return nil, fmt.Errorf("%w: missing tag 5F24 (expiry date)", entity.ErrInvalidTag)
	}
	if cvmValue == nil {
		return nil, fmt.Errorf("%w: missing tag 9F34 (CVM results)", entity.ErrInvalidTag)
	}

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
