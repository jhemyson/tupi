package fakes

import (
	"context"
	"sync"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
)

var _ usecase.Gateway = (*FakeGateway)(nil)

// FakeGateway is a configurable test double for usecase.Gateway.
type FakeGateway struct {
	mu              sync.Mutex
	AlwaysApprove   bool
	SimulateTimeout bool
	Calls           []entity.AuthRequest
}

// Authorize records the call and returns a configured response.
func (g *FakeGateway) Authorize(_ context.Context, req entity.AuthRequest) (entity.AuthResponse, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Calls = append(g.Calls, req)

	if g.SimulateTimeout {
		return entity.AuthResponse{}, entity.ErrGatewayTimeout
	}
	if g.AlwaysApprove {
		return entity.AuthResponse{Approved: true, ResponseCode: "00", AuthCode: "FAKE01"}, nil
	}
	return entity.AuthResponse{Approved: false, ResponseCode: "05"}, nil
}
