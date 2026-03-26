package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	sharedatabase "github.com/jhemyson/emv-processor/internal/shared/database"
	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
)

func newTestRepo(t *testing.T) *SQLiteRepository {
	t.Helper()
	db, err := sharedatabase.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	if err := sharedatabase.RunMigrations(db); err != nil {
		db.Close()
		t.Fatalf("failed to run migrations: %v", err)
	}
	repo := NewSQLiteRepository(db, &observability.FakeTracer{}, &observability.FakeRepositoryMetrics{})
	t.Cleanup(func() { repo.Close() })
	return repo
}

func TestRepoSaveAndFindByID(t *testing.T) {
	t.Parallel()
	repo := newTestRepo(t)
	ctx := context.Background()

	tx := entity.TransactionRecord{
		ID: "tx-001", MaskedPAN: "411111******1111", Amount: 10000,
		Currency: "BRL", AuthResult: "approved", AuthCode: "ABC123", Timestamp: time.Now(),
	}
	if err := repo.Save(ctx, tx); err != nil {
		t.Fatalf("save error: %v", err)
	}

	found, err := repo.FindByID(ctx, "tx-001")
	if err != nil {
		t.Fatalf("find error: %v", err)
	}
	if found.ID != "tx-001" || found.AuthResult != "approved" {
		t.Errorf("unexpected record: %+v", found)
	}
}

func TestRepoFindByIDNotFound(t *testing.T) {
	t.Parallel()
	repo := newTestRepo(t)
	_, err := repo.FindByID(context.Background(), "nonexistent")
	if !errors.Is(err, sharederrors.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRepoListOrdered(t *testing.T) {
	t.Parallel()
	repo := newTestRepo(t)
	ctx := context.Background()

	now := time.Now()
	_ = repo.Save(ctx, entity.TransactionRecord{ID: "old", MaskedPAN: "411111******1111", Amount: 5000, Currency: "BRL", AuthResult: "approved", AuthCode: "OLD123", Timestamp: now.Add(-1 * time.Hour)})
	_ = repo.Save(ctx, entity.TransactionRecord{ID: "new", MaskedPAN: "411111******1111", Amount: 7500, Currency: "BRL", AuthResult: "declined", Timestamp: now})

	records, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	if len(records) != 2 || records[0].ID != "new" {
		t.Errorf("expected newest first, got %+v", records)
	}
}

func TestRepoSaveValidationError(t *testing.T) {
	t.Parallel()
	repo := newTestRepo(t)
	err := repo.Save(context.Background(), entity.TransactionRecord{})
	if err == nil {
		t.Error("expected validation error")
	}
}
