package iso8583

import (
	"fmt"
	"time"
)

// currencyMap maps ISO 4217 alpha codes to numeric codes.
var currencyMap = map[string]string{
	"BRL": "986",
	"USD": "840",
	"EUR": "978",
	"GBP": "826",
	"JPY": "392",
}

// CurrencyToNumeric converts an ISO 4217 alpha currency code to its numeric representation.
func CurrencyToNumeric(alpha string) (string, error) {
	code, ok := currencyMap[alpha]
	if !ok {
		return "", fmt.Errorf("unknown currency: %s", alpha)
	}
	return code, nil
}

// NewAuthRequest builds an authorization request message (MTI 0100) with
// fields 2, 3, 4, 11, 12, 13, and 49.
// The now parameter is used to populate fields 12 (time) and 13 (date).
func NewAuthRequest(pan string, amount int64, currency string, stan string, now time.Time) (*Message, error) {
	currCode, err := CurrencyToNumeric(currency)
	if err != nil {
		return nil, err
	}

	msg := &Message{
		MTI: "0100",
		Fields: map[int][]byte{
			2:  []byte(pan),
			3:  []byte("000000"),
			4:  []byte(fmt.Sprintf("%012d", amount)),
			11: []byte(fmt.Sprintf("%06s", stan)),
			12: []byte(now.Format("150405")),
			13: []byte(now.Format("0102")),
			49: []byte(currCode),
		},
	}

	return msg, nil
}

// ParseAuthResponse unmarshals a response, verifies MTI "0110", and extracts
// the response code (field 39) and authorization code (field 38).
func ParseAuthResponse(data []byte) (responseCode string, authCode string, err error) {
	msg, err := Unmarshal(data)
	if err != nil {
		return "", "", fmt.Errorf("unmarshal: %w", err)
	}

	if msg.MTI != "0110" {
		return "", "", fmt.Errorf("expected MTI 0110, got %s", msg.MTI)
	}

	rc, ok := msg.Fields[39]
	if !ok {
		return "", "", fmt.Errorf("field 39 (response code) missing")
	}

	ac, ok := msg.Fields[38]
	if !ok {
		return "", "", fmt.Errorf("field 38 (authorization code) missing")
	}

	return string(rc), string(ac), nil
}
