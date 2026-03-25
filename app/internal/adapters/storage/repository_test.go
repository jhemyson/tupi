package storage_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/adapters/storage"
	"github.com/jhemyson/emv-processor/internal/domain"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// newTestRepo creates an in-memory SQLiteRepository for testing.
func newTestRepo(t *testing.T) *storage.SQLiteRepository {
	t.Helper()
	repo, err := storage.NewSQLiteRepository(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteRepository: %v", err)
	}
	t.Cleanup(func() { repo.Close() })
	return repo
}

func validRecord(id string, ts time.Time) ports.TransactionRecord {
	return ports.TransactionRecord{
		ID:          id,
		MaskedPAN:   "1234****5678",
		Amount:      99.95,
		Currency:    "BRL",
		AuthResult:  "approved",
		AuthCode:    "ABC123",
		ErrorDetail: "",
		Timestamp:   ts,
	}
}

func TestSaveAndFindByID(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()
	now := time.Now().Truncate(time.Second).UTC()

	rec := validRecord("tx-001", now)

	if err := repo.Save(ctx, rec); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := repo.FindByID(ctx, "tx-001")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if got.ID != rec.ID {
		t.Errorf("ID = %q, want %q", got.ID, rec.ID)
	}
	if got.MaskedPAN != rec.MaskedPAN {
		t.Errorf("MaskedPAN = %q, want %q", got.MaskedPAN, rec.MaskedPAN)
	}
	if got.Amount != rec.Amount {
		t.Errorf("Amount = %v, want %v", got.Amount, rec.Amount)
	}
	if got.Currency != rec.Currency {
		t.Errorf("Currency = %q, want %q", got.Currency, rec.Currency)
	}
	if got.AuthResult != rec.AuthResult {
		t.Errorf("AuthResult = %q, want %q", got.AuthResult, rec.AuthResult)
	}
	if got.AuthCode != rec.AuthCode {
		t.Errorf("AuthCode = %q, want %q", got.AuthCode, rec.AuthCode)
	}
	if got.ErrorDetail != rec.ErrorDetail {
		t.Errorf("ErrorDetail = %q, want %q", got.ErrorDetail, rec.ErrorDetail)
	}
	if !got.Timestamp.Equal(rec.Timestamp) {
		t.Errorf("Timestamp = %v, want %v", got.Timestamp, rec.Timestamp)
	}
}

func TestFindByID_NotFound(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	_, err := repo.FindByID(ctx, "nonexistent")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindByID error = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestList_OrderByTimestampDesc(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	oldest := validRecord("tx-old", base)
	middle := validRecord("tx-mid", base.Add(1*time.Hour))
	newest := validRecord("tx-new", base.Add(2*time.Hour))

	// Insert in non-chronological order to verify ORDER BY.
	for _, rec := range []ports.TransactionRecord{middle, oldest, newest} {
		if err := repo.Save(ctx, rec); err != nil {
			t.Fatalf("Save(%s): %v", rec.ID, err)
		}
	}

	records, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("List returned %d records, want 3", len(records))
	}

	want := []string{"tx-new", "tx-mid", "tx-old"}
	for i, id := range want {
		if records[i].ID != id {
			t.Errorf("records[%d].ID = %q, want %q", i, records[i].ID, id)
		}
	}
}

func TestSave_MaskedPAN_Asterisks(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	rec := validRecord("tx-masked", time.Now().UTC().Truncate(time.Second))
	rec.MaskedPAN = "4111****1111"

	if err := repo.Save(ctx, rec); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := repo.FindByID(ctx, "tx-masked")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if !strings.Contains(got.MaskedPAN, "*") {
		t.Errorf("stored MaskedPAN %q does not contain asterisks", got.MaskedPAN)
	}
	if got.MaskedPAN != "4111****1111" {
		t.Errorf("MaskedPAN = %q, want %q", got.MaskedPAN, "4111****1111")
	}
}

func TestSave_ValidationError(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	invalid := ports.TransactionRecord{} // empty, will fail validation
	err := repo.Save(ctx, invalid)
	if err == nil {
		t.Fatal("Save with invalid record should return error")
	}
}

func TestList_Empty(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	records, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if records != nil {
		t.Errorf("List on empty db returned %v, want nil", records)
	}
}
