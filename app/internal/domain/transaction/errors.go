package transaction

import "errors"

// ErrGatewayTimeout is returned when the gateway does not respond within the deadline.
var ErrGatewayTimeout = errors.New("gateway timeout")

// ErrGatewayUnavailable is returned when the gateway cannot be reached.
var ErrGatewayUnavailable = errors.New("gateway unavailable")

// ErrTransactionFailed is returned when a transaction is rejected by the gateway or an internal rule.
var ErrTransactionFailed = errors.New("transaction failed")
