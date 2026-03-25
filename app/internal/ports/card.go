package ports

import "time"

// CardData holds the extracted data from an EMV chip card.
type CardData struct {
	PAN        string
	ExpiryDate time.Time
	CVMResults [3]byte
}

// CardReader extracts card data from raw TLV bytes.
type CardReader interface {
	// ReadCard parses TLV-encoded chip data and returns the extracted card information.
	ReadCard(tlvData []byte) (*CardData, error)
}
