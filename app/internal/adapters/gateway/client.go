package gateway

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check: Client must satisfy the ports.Gateway interface.
var _ ports.Gateway = (*Client)(nil)

// Client is a gateway client that communicates with an acquiring network using
// a length-prefixed (2-byte big-endian) JSON protocol over TCP or TLS.
type Client struct {
	addr      string
	tlsConfig *tls.Config
}

// NewClient creates a new gateway client. Pass a nil tlsConfig for plain TCP.
func NewClient(addr string, tlsConfig *tls.Config) *Client {
	return &Client{
		addr:      addr,
		tlsConfig: tlsConfig,
	}
}

// Authorize sends an authorization request to the gateway and returns the
// response. It validates the request, connects to the server, transmits a
// length-prefixed JSON message, reads the response, and maps the result.
// ResponseCode "00" maps to Approved=true; anything else maps to Approved=false.
func (c *Client) Authorize(ctx context.Context, req ports.AuthRequest) (ports.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return ports.AuthResponse{}, fmt.Errorf("gateway client: %w", err)
	}

	conn, err := c.dial(ctx)
	if err != nil {
		return ports.AuthResponse{}, fmt.Errorf("gateway client dial: %w", err)
	}
	defer conn.Close()

	// Propagate context deadline to the connection.
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return ports.AuthResponse{}, fmt.Errorf("gateway client set deadline: %w", err)
		}
	}

	wireReq := RequestMessage{
		MTI:        "0100",
		PAN:        req.MaskedPAN,
		Amount:     req.Amount,
		Currency:   req.Currency,
		STAN:       req.TransactionID,
		TerminalID: "TERM001",
	}

	if err := c.send(conn, wireReq); err != nil {
		return ports.AuthResponse{}, fmt.Errorf("gateway client send: %w", err)
	}

	var wireResp ResponseMessage
	if err := c.receive(conn, &wireResp); err != nil {
		return ports.AuthResponse{}, fmt.Errorf("gateway client receive: %w", err)
	}

	return ports.AuthResponse{
		Approved:     wireResp.ResponseCode == "00",
		ResponseCode: wireResp.ResponseCode,
		AuthCode:     wireResp.AuthCode,
	}, nil
}

// dial establishes a TCP or TLS connection to the gateway server.
func (c *Client) dial(ctx context.Context) (net.Conn, error) {
	dialer := &net.Dialer{}
	if c.tlsConfig != nil {
		return tls.DialWithDialer(dialer, "tcp", c.addr, c.tlsConfig)
	}
	return dialer.DialContext(ctx, "tcp", c.addr)
}

// send marshals v to JSON and writes it as a length-prefixed message.
func (c *Client) send(conn net.Conn, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	var length [2]byte
	binary.BigEndian.PutUint16(length[:], uint16(len(data)))

	if _, err := conn.Write(length[:]); err != nil {
		return err
	}
	_, err = conn.Write(data)
	return err
}

// receive reads a length-prefixed JSON message and unmarshals it into v.
func (c *Client) receive(conn net.Conn, v any) error {
	var length uint16
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return err
	}

	payload := make([]byte, length)
	if _, err := readFull(conn, payload); err != nil {
		return err
	}

	return json.Unmarshal(payload, v)
}
