package entity

import (
	"errors"
	"fmt"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

// EMV errors
var ErrMalformedTLV = errors.New("malformed TLV data")
var ErrInvalidTag = errors.New("invalid or missing EMV tag")

// Gateway errors
var ErrGatewayTimeout = errors.New("gateway timeout")
var ErrGatewayUnavailable = errors.New("gateway unavailable")
var ErrTransactionFailed = errors.New("transaction failed")

// Validation errors (wrap shared.ErrValidation for errors.Is)
var ErrInvalidPAN = fmt.Errorf("invalid PAN: %w", sharederrors.ErrValidation)
var ErrLuhnFailed = fmt.Errorf("Luhn check failed: %w", sharederrors.ErrValidation)
var ErrExpiredCard = fmt.Errorf("card expired: %w", sharederrors.ErrValidation)
var ErrUnsupportedCVM = fmt.Errorf("unsupported CVM method: %w", sharederrors.ErrValidation)
var ErrInvalidAmount = fmt.Errorf("invalid amount: %w", sharederrors.ErrValidation)
var ErrInvalidExpiryDate = fmt.Errorf("invalid expiry date: %w", sharederrors.ErrValidation)
var ErrInvalidEMVData = fmt.Errorf("invalid EMV data: %w", sharederrors.ErrValidation)
var ErrInvalidTransactionState = fmt.Errorf("invalid transaction state: %w", sharederrors.ErrValidation)
var ErrInconsistentAuthResponse = fmt.Errorf("inconsistent authorization response: %w", sharederrors.ErrValidation)
