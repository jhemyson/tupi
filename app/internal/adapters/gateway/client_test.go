package gateway_test

import (
	"context"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/adapters/gateway"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that Client implements ports.Gateway.
var _ ports.Gateway = (*gateway.Client)(nil)

// startTestServer starts a mock gateway server on a random port and returns
// its address. It registers cleanup to cancel the server on test completion.
func startTestServer(t *testing.T) string {
	t.Helper()

	srv := gateway.NewServer(":0", nil)

	ctx, cancel := context.WithCancel(context.Background())

	started := make(chan struct{})
	go func() {
		// Wait briefly for the listener to bind, then signal.
		for srv.Addr() == "" {
			time.Sleep(time.Millisecond)
		}
		close(started)
	}()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(ctx)
	}()

	// Wait until the server is listening.
	select {
	case <-started:
	case err := <-errCh:
		cancel()
		t.Fatalf("server failed to start: %v", err)
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("server did not start within 3 seconds")
	}

	t.Cleanup(func() {
		cancel()
		// Wait for graceful shutdown.
		select {
		case <-errCh:
		case <-time.After(3 * time.Second):
		}
	})

	return srv.Addr()
}

func TestAuthorize_Success(t *testing.T) {
	t.Parallel()

	addr := startTestServer(t)
	client := gateway.NewClient(addr, nil)

	req := ports.AuthRequest{
		TransactionID: "txn-001",
		MaskedPAN:     "4111****1111",
		Amount:        100.50,
		Currency:      "USD",
		CVMMethod:     0x01,
		EMVData:       []byte{0xDE, 0xAD},
	}

	resp, err := client.Authorize(context.Background(), req)
	if err != nil {
		t.Fatalf("Authorize() returned unexpected error: %v", err)
	}

	if resp.ResponseCode != "00" && resp.ResponseCode != "05" {
		t.Errorf("unexpected response code: %q", resp.ResponseCode)
	}

	if resp.ResponseCode == "00" && !resp.Approved {
		t.Error("expected Approved=true when ResponseCode is 00")
	}
	if resp.ResponseCode != "00" && resp.Approved {
		t.Error("expected Approved=false when ResponseCode is not 00")
	}

	if len(resp.AuthCode) != 6 {
		t.Errorf("expected 6-char AuthCode, got %q", resp.AuthCode)
	}
}

func TestAuthorize_ContextTimeout(t *testing.T) {
	t.Parallel()

	addr := startTestServer(t)
	client := gateway.NewClient(addr, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Give the context time to expire before dialling.
	time.Sleep(1 * time.Millisecond)

	req := ports.AuthRequest{
		TransactionID: "txn-002",
		MaskedPAN:     "4111****1111",
		Amount:        50.00,
		Currency:      "EUR",
	}

	_, err := client.Authorize(ctx, req)
	if err == nil {
		t.Fatal("expected error from expired context, got nil")
	}
}

func TestAuthorize_ValidationError(t *testing.T) {
	t.Parallel()

	client := gateway.NewClient("localhost:0", nil)

	// Empty request should fail validation.
	_, err := client.Authorize(context.Background(), ports.AuthRequest{})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}
