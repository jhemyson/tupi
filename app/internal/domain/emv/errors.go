package emv

import "errors"

// ErrMalformedTLV is returned when a TLV byte stream cannot be decoded.
var ErrMalformedTLV = errors.New("malformed TLV data")

// ErrInvalidTag is returned when a required EMV tag is missing or invalid.
var ErrInvalidTag = errors.New("invalid or missing EMV tag")
