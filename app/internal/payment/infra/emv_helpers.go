package infra

import (
	"fmt"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

// extractPANFromTLV parses TLV data and extracts the PAN from tag 5A.
func extractPANFromTLV(tlvData []byte) (string, error) {
	parser := tlv.NewParser()
	elements, err := parser.Parse(tlvData)
	if err != nil {
		return "", fmt.Errorf("parse TLV: %w", err)
	}

	for _, elem := range elements {
		if len(elem.Tag) == 1 && elem.Tag[0] == 0x5A {
			return bcd.ToString(elem.Value), nil
		}
	}

	return "", fmt.Errorf("%w: missing tag 5A (PAN)", entity.ErrInvalidTag)
}
