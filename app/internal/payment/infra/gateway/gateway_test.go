package gateway

import (
	"context"
	"crypto/tls"
	"testing"
	"time"

	paymentemv "github.com/jhemyson/emv-processor/internal/payment/emv"
	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
)

func TestGatewayClientImplementsInterface(t *testing.T) {
	var _ usecase.Gateway = (*Client)(nil)
}

func TestGatewayAuthorizeSuccess(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	codec := iso8583.NewCodec()
	srv := NewServer(":0", nil, codec)
	startErr := make(chan error, 1)
	go func() { startErr <- srv.Start(ctx) }()

	select {
	case <-srv.Ready():
	case err := <-startErr:
		t.Fatalf("server failed to start: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not become ready within 5s")
	}

	card := paymentemv.NewDefaultCard()
	client := NewClient(srv.Addr(), nil, NewSequentialSTAN(), codec)
	resp, err := client.Authorize(context.Background(), entity.AuthRequest{
		TransactionID: "tx-001",
		MaskedPAN:     "411111******1111",
		Amount:        10000,
		Currency:      "BRL",
		CVMMethod:     0x1F,
		EMVData:       card.TLVData(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ResponseCode == "" {
		t.Error("expected response code")
	}
}

func TestGatewayAuthorizeContextTimeout(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(1 * time.Millisecond)

	card := paymentemv.NewDefaultCard()
	client := NewClient("localhost:99999", nil, NewSequentialSTAN(), iso8583.NewCodec())
	_, err := client.Authorize(ctx, entity.AuthRequest{
		TransactionID: "tx-002",
		MaskedPAN:     "411111******1111",
		Amount:        5000,
		Currency:      "BRL",
		CVMMethod:     0x1F,
		EMVData:       card.TLVData(),
	})
	if err == nil {
		t.Error("expected error on timeout")
	}
}

func TestGatewayAuthorizeValidationError(t *testing.T) {
	t.Parallel()
	client := NewClient("localhost:0", nil, NewSequentialSTAN(), iso8583.NewCodec())
	_, err := client.Authorize(context.Background(), entity.AuthRequest{})
	if err == nil {
		t.Error("expected validation error")
	}
}

func TestGatewayDialRespectsContextWithTLS(t *testing.T) {
	t.Parallel()

	card := paymentemv.NewDefaultCard()
	// Create a client with a dummy TLS config pointing to unreachable address
	tlsConfig := &tls.Config{InsecureSkipVerify: true}
	client := NewClient("192.0.2.1:8583", tlsConfig, NewSequentialSTAN(), iso8583.NewCodec())

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Authorize(ctx, entity.AuthRequest{
		TransactionID: "tx-tls",
		MaskedPAN:     "411111******1111",
		Amount:        1000,
		Currency:      "BRL",
		CVMMethod:     0x1F,
		EMVData:       card.TLVData(),
	})
	if err == nil {
		t.Fatal("expected error on context timeout during TLS dial")
	}
}
