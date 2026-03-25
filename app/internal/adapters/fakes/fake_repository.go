package fakes

import (
	"context"
	"sort"
	"sync"

	"github.com/jhemyson/emv-processor/internal/domain"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// FakeRepository is an in-memory test double for ports.TransactionRepository.
type FakeRepository struct {
	mu      sync.RWMutex
	records map[string]ports.TransactionRecord
}

var _ ports.TransactionRepository = (*FakeRepository)(nil)

// NewFakeRepository creates a new empty FakeRepository.
func NewFakeRepository() *FakeRepository {
	return &FakeRepository{
		records: make(map[string]ports.TransactionRecord),
	}
}

// Save persists a transaction record in memory.
func (r *FakeRepository) Save(_ context.Context, tx ports.TransactionRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[tx.ID] = tx
	return nil
}

// FindByID retrieves a transaction by ID, returns domain.ErrNotFound if missing.
func (r *FakeRepository) FindByID(_ context.Context, id string) (ports.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rec, ok := r.records[id]
	if !ok {
		return ports.TransactionRecord{}, domain.ErrNotFound
	}
	return rec, nil
}

// List returns all records sorted by timestamp descending.
func (r *FakeRepository) List(_ context.Context) ([]ports.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]ports.TransactionRecord, 0, len(r.records))
	for _, rec := range r.records {
		result = append(result, rec)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})

	return result, nil
}
