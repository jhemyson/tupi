package gateway

import (
	"sync"
	"testing"
)

func TestSTANFirstCall(t *testing.T) {
	t.Parallel()
	s := NewSequentialSTAN()
	got := s.Next()
	if got != "000001" {
		t.Errorf("first call: got %q, want %q", got, "000001")
	}
}

func TestSTANSequential(t *testing.T) {
	t.Parallel()
	s := NewSequentialSTAN()
	want := []string{"000001", "000002", "000003"}
	for i, w := range want {
		got := s.Next()
		if got != w {
			t.Errorf("call %d: got %q, want %q", i+1, got, w)
		}
	}
}

func TestSTANWrap(t *testing.T) {
	t.Parallel()
	s := NewSequentialSTAN()
	s.counter = 999999
	got := s.Next()
	if got != "000001" {
		t.Errorf("wrap: got %q, want %q", got, "000001")
	}
}

func TestSTANConcurrent(t *testing.T) {
	t.Parallel()
	s := NewSequentialSTAN()

	const goroutines = 100
	const callsPerGoroutine = 10
	results := make(chan string, goroutines*callsPerGoroutine)

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range callsPerGoroutine {
				results <- s.Next()
			}
		}()
	}
	wg.Wait()
	close(results)

	seen := make(map[string]struct{}, goroutines*callsPerGoroutine)
	for v := range results {
		if _, dup := seen[v]; dup {
			t.Fatalf("duplicate STAN: %s", v)
		}
		seen[v] = struct{}{}
	}

	if len(seen) != goroutines*callsPerGoroutine {
		t.Errorf("expected %d unique values, got %d", goroutines*callsPerGoroutine, len(seen))
	}
}
