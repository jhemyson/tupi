package usecase

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/entity"
	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
	"github.com/jhemyson/emv-processor/pkg/masker"
)

// -- Inline fakes for testing --

type fakeCardReader struct {
	cardData *entity.CardData
	err      error
}

func (f *fakeCardReader) ReadCard(_ []byte) (*entity.CardData, error) {
	return f.cardData, f.err
}

type fakeCardValidator struct {
	err error
}

func (f *fakeCardValidator) ValidateCard(_ context.Context, _ *entity.CardData) error {
	return f.err
}

type fakeGateway struct {
	mu              sync.Mutex
	alwaysApprove   bool
	simulateTimeout bool
	calls           []entity.AuthRequest
}

func (g *fakeGateway) Authorize(_ context.Context, req entity.AuthRequest) (entity.AuthResponse, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls = append(g.calls, req)

	if g.simulateTimeout {
		return entity.AuthResponse{}, entity.ErrGatewayTimeout
	}
	if g.alwaysApprove {
		return entity.AuthResponse{Approved: true, ResponseCode: "00", AuthCode: "FAKE01"}, nil
	}
	return entity.AuthResponse{Approved: false, ResponseCode: "05", AuthCode: ""}, nil
}

type fakeRepository struct {
	mu      sync.RWMutex
	records map[string]entity.TransactionRecord
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{records: make(map[string]entity.TransactionRecord)}
}

func (r *fakeRepository) Save(_ context.Context, tx entity.TransactionRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[tx.ID] = tx
	return nil
}

func (r *fakeRepository) FindByID(_ context.Context, id string) (entity.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[id]
	if !ok {
		return entity.TransactionRecord{}, sharederrors.ErrNotFound
	}
	return rec, nil
}

func (r *fakeRepository) List(_ context.Context) ([]entity.TransactionRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]entity.TransactionRecord, 0, len(r.records))
	for _, rec := range r.records {
		result = append(result, rec)
	}
	return result, nil
}

func (r *fakeRepository) Close() error {
	return nil
}

// -- Test harness --

type testHarness struct {
	cardReader *fakeCardReader
	validator  *fakeCardValidator
	gateway    *fakeGateway
	store      TransactionRepository
	logger     *observability.FakeLogger
	tracer     *observability.FakeTracer
	metrics    *observability.FakeMetrics
	uc         *ProcessTransactionUseCase
}

func newHarness(opts ...func(*testHarness)) *testHarness {
	h := &testHarness{
		cardReader: &fakeCardReader{
			cardData: &entity.CardData{
				PAN:        "4111111111111111",
				ExpiryDate: time.Now().AddDate(1, 0, 0),
				CVMResults: [3]byte{0x1F, 0x03, 0x02},
			},
		},
		validator: &fakeCardValidator{},
		gateway:   &fakeGateway{alwaysApprove: true},
		store:     newFakeRepository(),
		logger:    &observability.FakeLogger{},
		tracer:    &observability.FakeTracer{},
		metrics:   &observability.FakeMetrics{},
	}
	for _, opt := range opts {
		opt(h)
	}
	h.uc = NewProcessTransactionUseCase(
		h.cardReader, h.validator, h.gateway, h.store,
		masker.NewMasker(), h.logger, h.tracer, h.metrics,
		WithTimeout(5*time.Second), WithMaxRetries(2),
	)
	return h
}

func TestProcessApproved(t *testing.T) {
	t.Parallel()
	h := newHarness()
	result, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Approved {
		t.Error("expected approved")
	}
	if result.MaskedPAN == "" || !strings.Contains(result.MaskedPAN, "*") {
		t.Errorf("expected masked PAN, got %q", result.MaskedPAN)
	}
	records, _ := h.store.List(context.Background())
	if len(records) != 1 || records[0].AuthResult != "approved" {
		t.Error("expected approved record saved")
	}
}

func TestProcessDeclined(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.gateway.alwaysApprove = false
	})
	result, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Approved {
		t.Error("expected declined")
	}
	records, _ := h.store.List(context.Background())
	if len(records) != 1 || records[0].AuthResult != "declined" {
		t.Error("expected declined record saved")
	}
}

func TestProcessInvalidPAN(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.validator.err = entity.ErrInvalidPAN
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	h.gateway.mu.Lock()
	calls := len(h.gateway.calls)
	h.gateway.mu.Unlock()
	if calls != 0 {
		t.Error("gateway should not be called on validation error")
	}
	records, _ := h.store.List(context.Background())
	if len(records) != 1 || records[0].AuthResult != "validation_error" {
		t.Error("expected validation_error record")
	}
}

func TestProcessExpiredCard(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.validator.err = entity.ErrExpiredCard
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	h.gateway.mu.Lock()
	calls := len(h.gateway.calls)
	h.gateway.mu.Unlock()
	if calls != 0 {
		t.Error("gateway should not be called")
	}
}

func TestProcessInvalidCVM(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.validator.err = entity.ErrUnsupportedCVM
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestProcessMalformedTLV(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.cardReader.err = entity.ErrMalformedTLV
		h.cardReader.cardData = nil
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	records, _ := h.store.List(context.Background())
	if len(records) != 0 {
		t.Error("no record should be saved on TLV parse error")
	}
}

func TestProcessGatewayTimeout(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.gateway.simulateTimeout = true
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	h.gateway.mu.Lock()
	calls := len(h.gateway.calls)
	h.gateway.mu.Unlock()
	if calls != 2 {
		t.Errorf("expected 2 gateway attempts, got %d", calls)
	}
	records, _ := h.store.List(context.Background())
	if len(records) != 1 || records[0].AuthResult != "communication_error" {
		t.Error("expected communication_error record")
	}
}

func TestProcessMaskedPANAlwaysContainsAsterisks(t *testing.T) {
	t.Parallel()
	h := newHarness()
	result, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result.MaskedPAN, "*") {
		t.Errorf("MaskedPAN should contain *, got %q", result.MaskedPAN)
	}
}

func TestProcessLoggerNeverContainsFullPAN(t *testing.T) {
	t.Parallel()
	h := newHarness()
	_, _ = h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	fullPAN := "4111111111111111"
	for _, entry := range h.logger.Entries {
		for _, arg := range entry.Args {
			if s, ok := arg.(string); ok && s == fullPAN {
				t.Errorf("full PAN found in log entry: %+v", entry)
			}
		}
	}
}

func TestProcessMetricsRecorded(t *testing.T) {
	t.Parallel()
	h := newHarness()
	_, _ = h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if len(h.metrics.Transactions) != 1 {
		t.Errorf("expected 1 transaction metric, got %d", len(h.metrics.Transactions))
	}
}

func TestProcessValidationErrorMetrics(t *testing.T) {
	t.Parallel()
	h := newHarness(func(h *testHarness) {
		h.validator.err = errors.New("validation failed")
	})
	_, _ = h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if len(h.metrics.ValidationErrors) != 1 {
		t.Errorf("expected 1 validation error metric, got %d", len(h.metrics.ValidationErrors))
	}
}

func TestProcessTracingSpans(t *testing.T) {
	t.Parallel()
	h := newHarness()
	_, _ = h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if len(h.tracer.Spans) != 3 {
		t.Errorf("expected 3 spans, got %d", len(h.tracer.Spans))
	}
	for i, span := range h.tracer.Spans {
		if !span.Ended {
			t.Errorf("span %d should be ended", i)
		}
	}
}

// -- Failing repository for Save-error tests --

type failingRepository struct {
	err error
}

func (r *failingRepository) Save(_ context.Context, _ entity.TransactionRecord) error {
	return r.err
}

func (r *failingRepository) FindByID(_ context.Context, _ string) (entity.TransactionRecord, error) {
	return entity.TransactionRecord{}, nil
}

func (r *failingRepository) List(_ context.Context) ([]entity.TransactionRecord, error) {
	return nil, nil
}

func (r *failingRepository) Close() error {
	return nil
}

func TestProcessSaveErrorFailsTransaction(t *testing.T) {
	t.Parallel()
	saveErr := errors.New("disk full")
	h := newHarness(func(h *testHarness) {
		h.store = &failingRepository{err: saveErr}
	})
	result, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error when save fails")
	}
	if result != nil {
		t.Error("expected nil result when save fails")
	}
	if !strings.Contains(err.Error(), "save transaction record") {
		t.Errorf("error should mention save failure, got: %v", err)
	}

	// Verify the error was also logged
	found := false
	for _, entry := range h.logger.Entries {
		if entry.Level == "error" && entry.Msg == "failed to save transaction record" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected log entry for save failure")
	}
}

func TestProcessValidationWithSaveErrorFailsWithSaveError(t *testing.T) {
	t.Parallel()
	saveErr := errors.New("disk full")
	h := newHarness(func(h *testHarness) {
		h.validator.err = entity.ErrInvalidPAN
		h.store = &failingRepository{err: saveErr}
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	// Save error takes precedence — the audit record must be persisted
	if !strings.Contains(err.Error(), "save transaction record") {
		t.Errorf("error should mention save failure, got: %v", err)
	}
}

func TestProcessGatewayErrorWithSaveErrorFailsWithSaveError(t *testing.T) {
	t.Parallel()
	saveErr := errors.New("disk full")
	h := newHarness(func(h *testHarness) {
		h.gateway.simulateTimeout = true
		h.store = &failingRepository{err: saveErr}
	})
	_, err := h.uc.Process(context.Background(), []byte{0x01}, 10000, "BRL")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "save transaction record") {
		t.Errorf("error should mention save failure, got: %v", err)
	}
}
