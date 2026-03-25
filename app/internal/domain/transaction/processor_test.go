package transaction_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/adapters/fakes"
	"github.com/jhemyson/emv-processor/internal/adapters/masker"
	"github.com/jhemyson/emv-processor/internal/domain/emv"
	"github.com/jhemyson/emv-processor/internal/domain/transaction"
	"github.com/jhemyson/emv-processor/internal/domain/validator"
)

// testHarness bundles all dependencies needed to exercise the Processor.
type testHarness struct {
	cardReader *emv.CardReaderImpl
	validator  *transaction.CompositeCardValidator
	gateway    *fakes.FakeGateway
	store      *fakes.FakeRepository
	masker     *masker.PANMaskerImpl
	logger     *fakes.FakeLogger
	tracer     *fakes.FakeTracer
	metrics    *fakes.FakeMetrics
	processor  *transaction.Processor
}

// newHarness creates a fully-wired testHarness with default test dependencies.
func newHarness(opts ...transaction.Option) *testHarness {
	cr := emv.NewCardReader()
	pan := validator.NewPANValidator()
	exp := validator.NewExpiryValidator()
	cvm := validator.NewCVMValidator()
	cv := transaction.NewCompositeCardValidator(pan, exp, cvm)
	gw := &fakes.FakeGateway{AlwaysApprove: true}
	st := fakes.NewFakeRepository()
	mk := masker.NewPANMasker()
	lg := &fakes.FakeLogger{}
	tr := &fakes.FakeTracer{}
	mt := &fakes.FakeMetrics{}

	// Use short timeout for tests.
	defaultOpts := []transaction.Option{
		transaction.WithTimeout(5 * time.Second),
		transaction.WithMaxRetries(3),
	}
	allOpts := append(defaultOpts, opts...)

	p := transaction.NewProcessor(cr, cv, gw, st, mk, lg, tr, mt, allOpts...)

	return &testHarness{
		cardReader: cr,
		validator:  cv,
		gateway:    gw,
		store:      st,
		masker:     mk,
		logger:     lg,
		tracer:     tr,
		metrics:    mt,
		processor:  p,
	}
}

// validTLV returns TLV-encoded data for a valid Visa test card.
func validTLV() []byte {
	card := emv.NewDefaultCard()
	return card.TLVData()
}

// expiredTLV returns TLV-encoded data for an expired card.
func expiredTLV() []byte {
	card := emv.NewCard(
		"4111111111111111",
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		[3]byte{0x1F, 0x03, 0x02},
	)
	return card.TLVData()
}

// invalidCVMTLV returns TLV-encoded data for a card with an unsupported CVM.
func invalidCVMTLV() []byte {
	card := emv.NewCard(
		"4111111111111111",
		time.Now().AddDate(1, 0, 0),
		[3]byte{0xFF, 0x00, 0x00}, // unsupported CVM method
	)
	return card.TLVData()
}

// invalidPANTLV returns TLV-encoded data for a card with a bad PAN (fails Luhn).
func invalidPANTLV() []byte {
	card := emv.NewCard(
		"4111111111111112", // fails Luhn
		time.Now().AddDate(1, 0, 0),
		[3]byte{0x1F, 0x03, 0x02},
	)
	return card.TLVData()
}

const (
	testPAN      = "4111111111111111"
	testAmount   = 100.00
	testCurrency = "USD"
)

func TestProcess_Approved(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = true

	result, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !result.Approved {
		t.Error("expected Approved=true")
	}
	if result.ID == "" {
		t.Error("expected non-empty ID")
	}
	if result.AuthCode == "" {
		t.Error("expected non-empty AuthCode for approved transaction")
	}

	// Verify record saved with "approved".
	records, _ := h.store.List(context.Background())
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].AuthResult != "approved" {
		t.Errorf("expected AuthResult=approved, got %s", records[0].AuthResult)
	}
}

func TestProcess_Declined(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = false

	result, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Approved {
		t.Error("expected Approved=false")
	}

	records, _ := h.store.List(context.Background())
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].AuthResult != "declined" {
		t.Errorf("expected AuthResult=declined, got %s", records[0].AuthResult)
	}
}

func TestProcess_InvalidPAN(t *testing.T) {
	t.Parallel()

	h := newHarness()

	_, err := h.processor.Process(context.Background(), invalidPANTLV(), testAmount, testCurrency)
	if err == nil {
		t.Fatal("expected error for invalid PAN")
	}

	// Gateway should NOT have been called.
	if len(h.gateway.Calls) != 0 {
		t.Errorf("expected gateway not called, got %d calls", len(h.gateway.Calls))
	}

	// A validation_error record should be saved.
	records, _ := h.store.List(context.Background())
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].AuthResult != "validation_error" {
		t.Errorf("expected AuthResult=validation_error, got %s", records[0].AuthResult)
	}
}

func TestProcess_ExpiredCard(t *testing.T) {
	t.Parallel()

	h := newHarness()

	_, err := h.processor.Process(context.Background(), expiredTLV(), testAmount, testCurrency)
	if err == nil {
		t.Fatal("expected error for expired card")
	}

	// Gateway should NOT have been called.
	if len(h.gateway.Calls) != 0 {
		t.Errorf("expected gateway not called, got %d calls", len(h.gateway.Calls))
	}
}

func TestProcess_InvalidCVM(t *testing.T) {
	t.Parallel()

	h := newHarness()

	_, err := h.processor.Process(context.Background(), invalidCVMTLV(), testAmount, testCurrency)
	if err == nil {
		t.Fatal("expected error for invalid CVM")
	}

	// Gateway should NOT have been called.
	if len(h.gateway.Calls) != 0 {
		t.Errorf("expected gateway not called, got %d calls", len(h.gateway.Calls))
	}
}

func TestProcess_MalformedTLV(t *testing.T) {
	t.Parallel()

	h := newHarness()

	_, err := h.processor.Process(context.Background(), []byte{0xFF, 0xFE}, testAmount, testCurrency)
	if err == nil {
		t.Fatal("expected error for malformed TLV")
	}

	// Gateway should NOT have been called.
	if len(h.gateway.Calls) != 0 {
		t.Errorf("expected gateway not called, got %d calls", len(h.gateway.Calls))
	}

	// No record should be saved for parse failures.
	records, _ := h.store.List(context.Background())
	if len(records) != 0 {
		t.Errorf("expected 0 records for malformed TLV, got %d", len(records))
	}
}

func TestProcess_GatewayTimeout(t *testing.T) {
	t.Parallel()

	h := newHarness(transaction.WithMaxRetries(2))
	h.gateway.SimulateTimeout = true

	_, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err == nil {
		t.Fatal("expected error for gateway timeout")
	}

	// A communication_error record should be saved.
	records, _ := h.store.List(context.Background())
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].AuthResult != "communication_error" {
		t.Errorf("expected AuthResult=communication_error, got %s", records[0].AuthResult)
	}
}

func TestProcess_MaskedPAN_ContainsAsterisks(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = true

	result, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !strings.Contains(result.MaskedPAN, "*") {
		t.Errorf("MaskedPAN should contain asterisks, got %q", result.MaskedPAN)
	}

	// Full PAN must NOT appear in the result.
	if result.MaskedPAN == testPAN {
		t.Error("MaskedPAN must not equal the full PAN")
	}
}

func TestProcess_LoggerNeverContainsFullPAN(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = true

	_, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for _, entry := range h.logger.Entries {
		// Check message.
		if strings.Contains(entry.Msg, testPAN) {
			t.Errorf("log message contains full PAN: %q", entry.Msg)
		}
		// Check args.
		for _, arg := range entry.Args {
			s := fmt.Sprintf("%v", arg)
			if strings.Contains(s, testPAN) {
				t.Errorf("log arg contains full PAN: %v", arg)
			}
		}
	}
}

func TestProcess_MetricsRecordTransaction(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = true

	_, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(h.metrics.Transactions) == 0 {
		t.Fatal("expected at least one transaction metric recorded")
	}

	found := false
	for _, m := range h.metrics.Transactions {
		if m.Result == "approved" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected transaction metric with result=approved")
	}
}

func TestProcess_MetricsRecordValidationError(t *testing.T) {
	t.Parallel()

	h := newHarness()

	_, _ = h.processor.Process(context.Background(), invalidPANTLV(), testAmount, testCurrency)

	if len(h.metrics.ValidationErrors) == 0 {
		t.Fatal("expected validation error metric recorded")
	}
}

func TestProcess_TracingSpans(t *testing.T) {
	t.Parallel()

	h := newHarness()
	h.gateway.AlwaysApprove = true

	_, err := h.processor.Process(context.Background(), validTLV(), testAmount, testCurrency)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(h.tracer.Spans) == 0 {
		t.Fatal("expected at least one span created")
	}

	span := h.tracer.Spans[0]
	if span.Name != "transaction.Process" {
		t.Errorf("expected span name=transaction.Process, got %s", span.Name)
	}
	if !span.Ended {
		t.Error("expected span to be ended")
	}
}
