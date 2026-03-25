// Package infra provides infrastructure implementations for the payment module.
package infra

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"sync"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
)

var _ usecase.Gateway = (*GatewayClient)(nil)

// RequestMessage is the wire-format request sent over the gateway protocol.
type RequestMessage struct {
	MTI        string  `json:"mti"`
	PAN        string  `json:"pan"`
	Amount     int64   `json:"amount"`
	Currency   string  `json:"currency"`
	STAN       string  `json:"stan"`
	TerminalID string  `json:"terminal_id"`
}

// ResponseMessage is the wire-format response returned by the gateway server.
type ResponseMessage struct {
	MTI          string `json:"mti"`
	ResponseCode string `json:"response_code"`
	AuthCode     string `json:"auth_code"`
}

// GatewayClient communicates with an acquiring network using a
// length-prefixed (2-byte big-endian) JSON protocol over TCP or TLS.
type GatewayClient struct {
	addr      string
	tlsConfig *tls.Config
}

// NewGatewayClient creates a new gateway client. Pass nil tlsConfig for plain TCP.
func NewGatewayClient(addr string, tlsConfig *tls.Config) *GatewayClient {
	return &GatewayClient{addr: addr, tlsConfig: tlsConfig}
}

// Authorize sends an authorization request and returns the response.
func (c *GatewayClient) Authorize(ctx context.Context, req entity.AuthRequest) (entity.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client: %w", err)
	}

	conn, err := c.dial(ctx)
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client dial: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return entity.AuthResponse{}, fmt.Errorf("gateway client set deadline: %w", err)
		}
	}

	wireReq := RequestMessage{
		MTI: "0100", PAN: req.MaskedPAN, Amount: req.Amount,
		Currency: req.Currency, STAN: req.TransactionID, TerminalID: "TERM001",
	}
	if err := sendMsg(conn, wireReq); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client send: %w", err)
	}

	var wireResp ResponseMessage
	if err := receiveMsg(conn, &wireResp); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client receive: %w", err)
	}

	resp := entity.AuthResponse{
		Approved:     wireResp.ResponseCode == "00",
		ResponseCode: wireResp.ResponseCode,
		AuthCode:     wireResp.AuthCode,
	}
	if err := resp.Validate(); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client invalid response: %w", err)
	}

	return resp, nil
}

func (c *GatewayClient) dial(ctx context.Context) (net.Conn, error) {
	if c.tlsConfig != nil {
		d := &tls.Dialer{Config: c.tlsConfig}
		return d.DialContext(ctx, "tcp", c.addr)
	}
	return (&net.Dialer{}).DialContext(ctx, "tcp", c.addr)
}

// GatewayServer is a mock acquiring-network gateway for testing.
type GatewayServer struct {
	addr      string
	tlsConfig *tls.Config
	listener  net.Listener
	mu        sync.Mutex
	done      chan struct{}
	ready     chan struct{}
}

// NewGatewayServer creates a new mock gateway server.
func NewGatewayServer(addr string, tlsConfig *tls.Config) *GatewayServer {
	return &GatewayServer{addr: addr, tlsConfig: tlsConfig, done: make(chan struct{}), ready: make(chan struct{})}
}

// Start begins listening. Blocks until ctx is cancelled.
func (s *GatewayServer) Start(ctx context.Context) error {
	var (
		ln  net.Listener
		err error
	)
	if s.tlsConfig != nil {
		ln, err = tls.Listen("tcp", s.addr, s.tlsConfig)
	} else {
		ln, err = net.Listen("tcp", s.addr)
	}
	if err != nil {
		return fmt.Errorf("gateway server listen: %w", err)
	}

	s.mu.Lock()
	s.listener = ln
	s.mu.Unlock()
	close(s.ready)

	var wg sync.WaitGroup
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	defer func() { wg.Wait(); close(s.done) }()

	for {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return fmt.Errorf("gateway server accept: %w", acceptErr)
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.handleConnection(conn)
		}()
	}
}

// Ready returns a channel that is closed when the server is listening.
func (s *GatewayServer) Ready() <-chan struct{} {
	return s.ready
}

// Addr returns the actual listener address.
func (s *GatewayServer) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

func (s *GatewayServer) handleConnection(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	var length uint16
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return
	}
	payload := make([]byte, length)
	if _, err := readFull(conn, payload); err != nil {
		return
	}

	var req RequestMessage
	if err := json.Unmarshal(payload, &req); err != nil {
		return
	}

	resp := ResponseMessage{MTI: "0110", ResponseCode: randomResponseCode(), AuthCode: randomAuthCode()}
	respBytes, _ := json.Marshal(resp)
	var respLen [2]byte
	binary.BigEndian.PutUint16(respLen[:], uint16(len(respBytes)))
	_, _ = conn.Write(respLen[:])
	_, _ = conn.Write(respBytes)
}

// Wire helpers
func sendMsg(conn net.Conn, v any) error {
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

func receiveMsg(conn net.Conn, v any) error {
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

func readFull(conn net.Conn, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := conn.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

const alphanumeric = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomResponseCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(100))
	if err != nil {
		return "05"
	}
	if n.Int64() < 70 {
		return "00"
	}
	return "05"
}

func randomAuthCode() string {
	code := make([]byte, 6)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphanumeric))))
		if err != nil {
			code[i] = 'X'
			continue
		}
		code[i] = alphanumeric[n.Int64()]
	}
	return string(code)
}
