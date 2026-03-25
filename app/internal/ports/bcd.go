package ports

// BCDDecoder converts Binary-Coded Decimal bytes into digit strings.
type BCDDecoder interface {
	// Decode converts BCD-encoded bytes to a string of digits.
	// Trailing 0xF padding is removed.
	Decode(data []byte) string
}
