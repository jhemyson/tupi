package ports

// TLVElement represents a single Tag-Length-Value element from a BER-TLV stream.
type TLVElement struct {
	Tag   []byte
	Value []byte
}

// TLVParser decodes and encodes BER-TLV byte streams.
type TLVParser interface {
	// Parse decodes a raw byte stream into a slice of TLVElement.
	Parse(data []byte) ([]TLVElement, error)

	// Encode serializes a slice of TLVElement back into raw bytes.
	Encode(elements []TLVElement) ([]byte, error)
}
