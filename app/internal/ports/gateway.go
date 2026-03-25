package ports

import "context"

// AuthRequest represents an authorization request sent to the acquiring gateway.
type AuthRequest struct {
	TransactionID string
	MaskedPAN     string
	Amount        float64
	Currency      string
	CVMMethod     byte
	EMVData       []byte
}

// AuthResponse represents the gateway's response to an authorization request.
type AuthResponse struct {
	Approved     bool
	ResponseCode string
	AuthCode     string
}

// Gateway sends authorization requests to an acquiring network.
type Gateway interface {
	// Authorize sends an authorization request and returns the response.
	Authorize(ctx context.Context, req AuthRequest) (AuthResponse, error)
}
