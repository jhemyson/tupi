// Package gateway provides the TCP client and mock server for
// payment gateway communication using a length-prefixed JSON protocol.
//
// The Client implements ports.Gateway and supports optional mTLS.
// The Server simulates an acquiring gateway with random approve/decline
// responses using crypto/rand for secure randomness.
package gateway
