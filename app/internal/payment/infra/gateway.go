// Package infra provides infrastructure implementations for the payment module.
package infra

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"math/big"
	"net"
	"sync"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
)

var _ usecase.Gateway = (*GatewayClient)(nil)

// MessageMarshaller handles ISO 8583 message encoding and decoding.
type MessageMarshaller interface {
	Marshal(msg *iso8583.Message) ([]byte, error)
	Unmarshal(data []byte) (*iso8583.Message, error)
	NewAuthRequest(pan string, amount int64, currency string, stan string, now time.Time) (*iso8583.Message, error)
	ParseAuthResponse(data []byte) (responseCode string, authCode string, err error)
}

// GatewayClient communicates with an acquiring network using a
// length-prefixed (2-byte big-endian) ISO 8583 binary protocol over TCP or TLS.
type GatewayClient struct {
	addr      string
	tlsConfig *tls.Config
	stan      STANGenerator
	codec     MessageMarshaller
}

// NewGatewayClient creates a new gateway client. Pass nil tlsConfig for plain TCP.
func NewGatewayClient(addr string, tlsConfig *tls.Config, stan STANGenerator, codec MessageMarshaller) *GatewayClient {
	return &GatewayClient{addr: addr, tlsConfig: tlsConfig, stan: stan, codec: codec}
}

// Authorize sends an authorization request and returns the response.
func (c *GatewayClient) Authorize(ctx context.Context, req entity.AuthRequest) (entity.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client: %w", err)
	}

	// Extract real PAN from EMV TLV data — NEVER log this value.
	realPAN, err := ExtractPAN(req.EMVData)
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client extract PAN: %w", err)
	}

	stan := c.stan.Next()

	msg, err := c.codec.NewAuthRequest(realPAN, req.Amount, req.Currency, stan, time.Now())
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client build request: %w", err)
	}

	payload, err := c.codec.Marshal(msg)
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client marshal: %w", err)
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

	if err := sendBinaryMsg(conn, payload); err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client send: %w", err)
	}

	respPayload, err := receiveBinaryMsg(conn)
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client receive: %w", err)
	}

	responseCode, authCode, err := c.codec.ParseAuthResponse(respPayload)
	if err != nil {
		return entity.AuthResponse{}, fmt.Errorf("gateway client parse response: %w", err)
	}

	resp := entity.AuthResponse{
		Approved:     responseCode == "00",
		ResponseCode: responseCode,
		AuthCode:     authCode,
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
	codec     MessageMarshaller
	listener  net.Listener
	mu        sync.Mutex
	done      chan struct{}
	ready     chan struct{}
}

// NewGatewayServer creates a new mock gateway server.
func NewGatewayServer(addr string, tlsConfig *tls.Config, codec MessageMarshaller) *GatewayServer {
	return &GatewayServer{addr: addr, tlsConfig: tlsConfig, codec: codec, done: make(chan struct{}), ready: make(chan struct{})}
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

	payload, err := receiveBinaryMsg(conn)
	if err != nil {
		return
	}

	reqMsg, err := s.codec.Unmarshal(payload)
	if err != nil || reqMsg.MTI != "0100" {
		return
	}

	respCode := randomResponseCode()
	authCode := randomAuthCode()

	respMsg := &iso8583.Message{
		MTI: "0110",
		Fields: map[int][]byte{
			38: []byte(authCode),
			39: []byte(respCode),
		},
	}

	respPayload, err := s.codec.Marshal(respMsg)
	if err != nil {
		return
	}

	_ = sendBinaryMsg(conn, respPayload)
}

// Binary wire helpers

func sendBinaryMsg(conn net.Conn, data []byte) error {
	if len(data) > 65535 {
		return fmt.Errorf("message too large: %d bytes (max 65535)", len(data))
	}
	var length [2]byte
	binary.BigEndian.PutUint16(length[:], uint16(len(data)))
	if _, err := conn.Write(length[:]); err != nil {
		return err
	}
	_, err := conn.Write(data)
	return err
}

func receiveBinaryMsg(conn net.Conn) ([]byte, error) {
	var length uint16
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return nil, err
	}
	payload := make([]byte, length)
	if _, err := readFull(conn, payload); err != nil {
		return nil, err
	}
	return payload, nil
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
