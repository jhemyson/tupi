package fakes

import (
	"context"
	"sort"
	"sync"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

var _ usecase.TransactionRepository = (*FakeRepository)(nil)

// FakeRepository is an in-memory test double for usecase.TransactionRepository.
type FakeRepository struct {
	mu      sync.RWMutex
	records map[string]entity.TransactionRecord
}

// NewFakeRepository creates a new empty FakeRepository.
func NewFakeRepository() *FakeRepository {
	return &FakeRepository{records: make(map[string]entity.TransactionRecord)}
}

// Save persists a transaction record in memory.
func (r *FakeRepository) Save(_ context.Context, tx entity.TransactionRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[tx.ID] = tx
	return nil
}

// FindByID retrieves a transaction by ID.
func (r *FakeRepository) FindByID(_ context.Context, id string) (entity.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[id]
	if !ok {
		return entity.TransactionRecord{}, sharederrors.ErrNotFound
	}
	return rec, nil
}

// List returns all records sorted by timestamp descending.
func (r *FakeRepository) List(_ context.Context) ([]entity.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]entity.TransactionRecord, 0, len(r.records))
	for _, rec := range r.records {
		result = append(result, rec)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})
	return result, nil
}
