// Package gateway provides the acquiring network client and mock server.
package gateway

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	paymentemv "github.com/jhemyson/emv-processor/internal/payment/emv"
	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
)

var _ usecase.Gateway = (*Client)(nil)

const gatewayObservabilityScope = "github.com/jhemyson/emv-processor/payment.gateway"

// MessageMarshaller handles ISO 8583 message encoding and decoding.
type MessageMarshaller interface {
	Marshal(msg *iso8583.Message) ([]byte, error)
	Unmarshal(data []byte) (*iso8583.Message, error)
	NewAuthRequest(pan string, amount int64, currency string, stan string, now time.Time) (*iso8583.Message, error)
	ParseAuthResponse(data []byte) (responseCode string, authCode string, err error)
}

// Client communicates with an acquiring network using a
// length-prefixed (2-byte big-endian) ISO 8583 binary protocol over TCP or TLS.
type Client struct {
	addr      string
	tlsConfig *tls.Config
	stan      STANGenerator
	codec     MessageMarshaller
	tracer    observability.Tracer
}

// ClientOption configures optional client dependencies.
type ClientOption func(*Client)

// WithClientTracer sets the tracer used by the gateway client.
func WithClientTracer(tracer observability.Tracer) ClientOption {
	return func(c *Client) {
		c.tracer = tracer
	}
}

// NewClient creates a new gateway client. Pass nil tlsConfig for plain TCP.
func NewClient(addr string, tlsConfig *tls.Config, stan STANGenerator, codec MessageMarshaller, opts ...ClientOption) *Client {
	if codec == nil {
		codec = iso8583.NewCodec()
	}
	client := &Client{
		addr:      addr,
		tlsConfig: tlsConfig,
		stan:      stan,
		codec:     codec,
		tracer:    observability.NewOTelTracer(gatewayObservabilityScope),
	}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

// Authorize sends an authorization request and returns the response.
func (c *Client) Authorize(ctx context.Context, req entity.AuthRequest) (entity.AuthResponse, error) {
	start := time.Now()
	ctx, span := c.tracer.StartSpan(ctx, "gateway.Authorize")
	defer span.End()
	span.SetAttribute("gateway.address", c.addr)
	span.SetAttribute("tls.enabled", fmt.Sprintf("%t", c.tlsConfig != nil))

	if err := req.Validate(); err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client: %w", err)
	}

	// Extract real PAN from EMV TLV data — NEVER log this value.
	realPAN, err := paymentemv.ExtractPAN(req.EMVData)
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client extract PAN: %w", err)
	}

	stan := c.stan.Next()

	msg, err := c.codec.NewAuthRequest(realPAN, req.Amount, req.Currency, stan, time.Now())
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client build request: %w", err)
	}
	if carrier := observability.InjectTraceContext(ctx); carrier["traceparent"] != "" {
		msg.Fields[63] = []byte(carrier["traceparent"])
	}

	payload, err := c.codec.Marshal(msg)
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client marshal: %w", err)
	}

	conn, err := c.dial(ctx)
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client dial: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			span.SetError(err)
			return entity.AuthResponse{}, fmt.Errorf("gateway client set deadline: %w", err)
		}
	}

	if err := sendBinaryMsg(conn, payload); err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client send: %w", err)
	}

	respPayload, err := receiveBinaryMsg(conn)
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client receive: %w", err)
	}

	responseCode, authCode, err := c.codec.ParseAuthResponse(respPayload)
	if err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client parse response: %w", err)
	}
	span.SetAttribute("gateway.response_code", responseCode)
	span.SetAttribute("gateway.duration_ms", fmt.Sprintf("%d", time.Since(start).Milliseconds()))

	resp := entity.AuthResponse{
		Approved:     responseCode == "00",
		ResponseCode: responseCode,
		AuthCode:     authCode,
	}
	if err := resp.Validate(); err != nil {
		span.SetError(err)
		return entity.AuthResponse{}, fmt.Errorf("gateway client invalid response: %w", err)
	}

	return resp, nil
}

func (c *Client) dial(ctx context.Context) (net.Conn, error) {
	if c.tlsConfig != nil {
		d := &tls.Dialer{Config: c.tlsConfig}
		return d.DialContext(ctx, "tcp", c.addr)
	}
	return (&net.Dialer{}).DialContext(ctx, "tcp", c.addr)
}

// Server is a mock acquiring-network gateway for testing.
type Server struct {
	addr      string
	tlsConfig *tls.Config
	codec     MessageMarshaller
	listener  net.Listener
	forced    gatewayBehavior
	mu        sync.Mutex
	done      chan struct{}
	ready     chan struct{}
	tracer    observability.Tracer
	metrics   observability.GatewayMetricsRecorder
}

// ServerOption configures optional server dependencies.
type ServerOption func(*Server)

// WithServerTracer sets the tracer used by the gateway server.
func WithServerTracer(tracer observability.Tracer) ServerOption {
	return func(s *Server) {
		s.tracer = tracer
	}
}

// WithServerMetrics sets the metrics recorder used by the gateway server.
func WithServerMetrics(metrics observability.GatewayMetricsRecorder) ServerOption {
	return func(s *Server) {
		s.metrics = metrics
	}
}

type gatewayBehavior struct {
	forcedResponseCode string
	forceCloseConn     bool
}

// NewServer creates a new mock gateway server.
func NewServer(addr string, tlsConfig *tls.Config, codec MessageMarshaller, opts ...ServerOption) *Server {
	if codec == nil {
		codec = iso8583.NewCodec()
	}
	server := &Server{
		addr:      addr,
		tlsConfig: tlsConfig,
		codec:     codec,
		forced:    loadGatewayBehaviorFromEnv(),
		done:      make(chan struct{}),
		ready:     make(chan struct{}),
		tracer:    observability.NewOTelTracer(gatewayObservabilityScope),
		metrics:   observability.NewGatewayMetrics(gatewayObservabilityScope),
	}
	for _, opt := range opts {
		opt(server)
	}
	return server
}

// Start begins listening. Blocks until ctx is cancelled.
func (s *Server) Start(ctx context.Context) error {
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
func (s *Server) Ready() <-chan struct{} {
	return s.ready
}

// Addr returns the actual listener address.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	start := time.Now()

	payload, err := receiveBinaryMsg(conn)
	if err != nil {
		return
	}

	reqMsg, err := s.codec.Unmarshal(payload)
	if err != nil || reqMsg.MTI != "0100" {
		s.metrics.RecordRequest(context.Background(), "invalid_request", "", time.Since(start).Seconds())
		return
	}

	ctx := context.Background()
	if traceparent, ok := reqMsg.Fields[63]; ok && len(traceparent) > 0 {
		ctx = observability.ExtractTraceContext(ctx, map[string]string{"traceparent": string(traceparent)})
	}
	ctx, span := s.tracer.StartSpan(ctx, "gateway.Server.HandleConnection")
	defer span.End()
	span.SetAttribute("tls.enabled", fmt.Sprintf("%t", s.tlsConfig != nil))

	respCode := randomResponseCode()
	if s.forced.forcedResponseCode != "" {
		respCode = s.forced.forcedResponseCode
	}
	authCode := randomAuthCode()
	outcome := "declined"
	if respCode == "00" {
		outcome = "approved"
	}
	span.SetAttribute("gateway.response_code", respCode)

	if s.forced.forceCloseConn {
		err := errors.New("forced gateway connection close")
		span.SetError(err)
		s.metrics.RecordRequest(ctx, "error", respCode, time.Since(start).Seconds())
		return
	}

	respMsg := &iso8583.Message{
		MTI: "0110",
		Fields: map[int][]byte{
			38: []byte(authCode),
			39: []byte(respCode),
		},
	}

	respPayload, err := s.codec.Marshal(respMsg)
	if err != nil {
		span.SetError(err)
		s.metrics.RecordRequest(ctx, "error", respCode, time.Since(start).Seconds())
		return
	}

	if err := sendBinaryMsg(conn, respPayload); err != nil {
		span.SetError(err)
		s.metrics.RecordRequest(ctx, "error", respCode, time.Since(start).Seconds())
		return
	}
	s.metrics.RecordRequest(ctx, outcome, respCode, time.Since(start).Seconds())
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

func loadGatewayBehaviorFromEnv() gatewayBehavior {
	behavior := gatewayBehavior{}

	code := strings.TrimSpace(os.Getenv("GATEWAY_FORCE_RESPONSE_CODE"))
	if isValidResponseCode(code) {
		behavior.forcedResponseCode = code
	}

	if enabled, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("GATEWAY_FORCE_CLOSE_CONNECTION"))); err == nil {
		behavior.forceCloseConn = enabled
	}

	return behavior
}

func isValidResponseCode(code string) bool {
	if len(code) != 2 {
		return false
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}
