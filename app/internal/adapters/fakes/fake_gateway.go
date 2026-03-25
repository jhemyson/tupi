package fakes

import (
	"context"
	"sync"

	"github.com/jhemyson/emv-processor/internal/domain/transaction"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// FakeGateway is a configurable test double for ports.Gateway.
type FakeGateway struct {
	mu              sync.Mutex
	AlwaysApprove   bool
	SimulateTimeout bool
	Calls           []ports.AuthRequest
}

var _ ports.Gateway = (*FakeGateway)(nil)

// Authorize records the request and returns a configured response.
func (g *FakeGateway) Authorize(_ context.Context, req ports.AuthRequest) (ports.AuthResponse, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.Calls = append(g.Calls, req)

	if g.SimulateTimeout {
		return ports.AuthResponse{}, transaction.ErrGatewayTimeout
	}

	if g.AlwaysApprove {
		return ports.AuthResponse{
			Approved:     true,
			ResponseCode: "00",
			AuthCode:     "FAKE01",
		}, nil
	}

	return ports.AuthResponse{
		Approved:     false,
		ResponseCode: "05",
		AuthCode:     "",
	}, nil
}
