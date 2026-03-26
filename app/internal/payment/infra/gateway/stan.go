package gateway

import (
	"fmt"
	"sync"
)

// STANGenerator generates System Trace Audit Numbers for ISO 8583 messages.
type STANGenerator interface {
	Next() string
}

// SequentialSTAN generates sequential 6-digit STAN values from "000001" to "999999",
// wrapping back to "000001" after reaching the maximum.
type SequentialSTAN struct {
	mu      sync.Mutex
	counter int
}

// NewSequentialSTAN creates a new SequentialSTAN starting at 0 (first call returns "000001").
func NewSequentialSTAN() *SequentialSTAN {
	return &SequentialSTAN{}
}

// Next returns the next STAN value as a zero-padded 6-digit string.
func (s *SequentialSTAN) Next() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++
	if s.counter > 999999 {
		s.counter = 1
	}

	return fmt.Sprintf("%06d", s.counter)
}
