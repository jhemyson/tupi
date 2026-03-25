// Package gateway implements a length-prefixed JSON gateway client and a mock
// gateway server for integration testing.
package gateway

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
)

const connectionTimeout = 10 * time.Second

// RequestMessage is the wire-format request sent over the gateway protocol.
type RequestMessage struct {
	MTI        string  `json:"mti"`
	PAN        string  `json:"pan"`
	Amount     float64 `json:"amount"`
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

// Server is a mock acquiring-network gateway that listens for length-prefixed
// JSON authorization requests and returns random approve/decline responses.
type Server struct {
	addr      string
	tlsConfig *tls.Config
	listener  net.Listener

	mu   sync.Mutex
	done chan struct{}
}

// NewServer creates a new mock gateway server. Pass a nil tlsConfig for plain
// TCP.
func NewServer(addr string, tlsConfig *tls.Config) *Server {
	return &Server{
		addr:      addr,
		tlsConfig: tlsConfig,
		done:      make(chan struct{}),
	}
}

// Start begins listening for connections. It blocks until ctx is cancelled,
// then performs a graceful shutdown.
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

	var wg sync.WaitGroup

	// Shutdown goroutine: close listener when context is done.
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	defer func() {
		wg.Wait()
		close(s.done)
	}()

	for {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			// If the context was cancelled the listener is closed; return cleanly.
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

// Addr returns the actual listener address, useful when started on ":0".
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// handleConnection reads one length-prefixed JSON request, writes one
// length-prefixed JSON response, then closes the connection.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(connectionTimeout)); err != nil {
		return
	}

	// Read 2-byte big-endian length prefix.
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

	resp := ResponseMessage{
		MTI:          "0110",
		ResponseCode: randomResponseCode(),
		AuthCode:     randomAuthCode(),
	}

	respBytes, err := json.Marshal(resp)
	if err != nil {
		return
	}

	var respLen [2]byte
	binary.BigEndian.PutUint16(respLen[:], uint16(len(respBytes)))

	_, _ = conn.Write(respLen[:])
	_, _ = conn.Write(respBytes)
}

// readFull reads exactly len(buf) bytes from r.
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

// randomResponseCode returns "00" (approved) ~70% of the time and "05"
// (declined) ~30% of the time, using crypto/rand.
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

const alphanumeric = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// randomAuthCode generates a 6-character alphanumeric authorization code
// using crypto/rand.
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
