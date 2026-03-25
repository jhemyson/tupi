package transaction

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// Compile-time check that Processor satisfies ports.TransactionProcessor.
var _ ports.TransactionProcessor = (*Processor)(nil)

// Default configuration values for the Processor.
const (
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 3
)

// Processor orchestrates the full EMV transaction flow: parsing TLV data,
// validating card information, masking the PAN, authorizing via a gateway
// (with retries), and persisting the transaction record.
//
// SECURITY: The full PAN is never written to logs, results, or stored records.
// It is masked immediately after card parsing.
type Processor struct {
	cardReader ports.CardReader
	validator  ports.CardValidator
	gateway    ports.Gateway
	store      ports.TransactionWriter
	masker     ports.PANMasker
	logger     ports.Logger
	tracer     ports.Tracer
	metrics    ports.MetricsRecorder
	timeout    time.Duration
	maxRetries int
}

// Option configures optional Processor parameters.
type Option func(*Processor)

// WithTimeout sets the per-attempt gateway authorization timeout.
func WithTimeout(d time.Duration) Option {
	return func(p *Processor) {
		p.timeout = d
	}
}

// WithMaxRetries sets the maximum number of gateway authorization attempts.
func WithMaxRetries(n int) Option {
	return func(p *Processor) {
		p.maxRetries = n
	}
}

// NewProcessor creates a Processor wired to the given dependencies.
// Optional behaviour can be configured via Option functions.
func NewProcessor(
	cardReader ports.CardReader,
	validator ports.CardValidator,
	gateway ports.Gateway,
	store ports.TransactionWriter,
	masker ports.PANMasker,
	logger ports.Logger,
	tracer ports.Tracer,
	metrics ports.MetricsRecorder,
	opts ...Option,
) *Processor {
	p := &Processor{
		cardReader: cardReader,
		validator:  validator,
		gateway:    gateway,
		store:      store,
		masker:     masker,
		logger:     logger,
		tracer:     tracer,
		metrics:    metrics,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Process executes the 6-step EMV transaction flow:
//  1. Parse TLV data into CardData
//  2. Validate card (PAN, expiry, CVM)
//  3. Mask PAN
//  4. Build and validate AuthRequest
//  5. Send to gateway with retry
//  6. Save record and return result
func (p *Processor) Process(ctx context.Context, tlvData []byte, amount float64, currency string) (*ports.TransactionResult, error) {
	start := time.Now()

	// Start tracing span.
	ctx, span := p.tracer.StartSpan(ctx, "transaction.Process")
	defer span.End()

	// Step 1: Parse TLV.
	cardData, err := p.cardReader.ReadCard(tlvData)
	if err != nil {
		span.SetError(err)
		p.logger.Error(ctx, "failed to parse TLV data", "error", err)
		return nil, fmt.Errorf("parse TLV: %w", err)
	}

	// Mask the PAN immediately — from this point on, only maskedPAN is used.
	maskedPAN := p.masker.Mask(cardData.PAN)
	txID := uuid.New().String()

	// Step 2: Validate card.
	if err := p.validator.ValidateCard(ctx, cardData); err != nil {
		span.SetError(err)
		p.logger.Warn(ctx, "card validation failed", "maskedPAN", maskedPAN, "error", err)
		p.metrics.RecordValidationError(ctx, "card_validation")

		// Save validation error record.
		_ = p.store.Save(ctx, ports.TransactionRecord{
			ID:          txID,
			MaskedPAN:   maskedPAN,
			Amount:      amount,
			Currency:    currency,
			AuthResult:  "validation_error",
			ErrorDetail: err.Error(),
			Timestamp:   time.Now(),
		})

		p.metrics.RecordTransaction(ctx, "validation_error", time.Since(start).Seconds())
		return nil, fmt.Errorf("card validation: %w", err)
	}

	// Step 3: maskedPAN already computed above.

	// Step 4: Build AuthRequest.
	req := ports.AuthRequest{
		TransactionID: txID,
		MaskedPAN:     maskedPAN,
		Amount:        amount,
		Currency:      currency,
		CVMMethod:     cardData.CVMResults[0],
		EMVData:       tlvData,
	}
	if err := req.Validate(); err != nil {
		span.SetError(err)
		return nil, fmt.Errorf("auth request validation: %w", err)
	}

	// Step 5: Send to gateway with retries.
	var resp ports.AuthResponse
	var gatewayErr error

	for attempt := 0; attempt < p.maxRetries; attempt++ {
		timeoutCtx, cancel := context.WithTimeout(ctx, p.timeout)
		resp, gatewayErr = p.gateway.Authorize(timeoutCtx, req)
		cancel()

		if gatewayErr == nil {
			break
		}

		p.logger.Warn(ctx, "gateway attempt failed",
			"attempt", attempt+1,
			"maxRetries", p.maxRetries,
			"maskedPAN", maskedPAN,
			"error", gatewayErr,
		)
	}

	if gatewayErr != nil {
		span.SetError(gatewayErr)
		p.logger.Error(ctx, "all gateway retries exhausted", "maskedPAN", maskedPAN, "error", gatewayErr)

		_ = p.store.Save(ctx, ports.TransactionRecord{
			ID:          txID,
			MaskedPAN:   maskedPAN,
			Amount:      amount,
			Currency:    currency,
			AuthResult:  "communication_error",
			ErrorDetail: gatewayErr.Error(),
			Timestamp:   time.Now(),
		})

		p.metrics.RecordTransaction(ctx, "communication_error", time.Since(start).Seconds())
		return nil, fmt.Errorf("gateway authorization: %w", gatewayErr)
	}

	// Step 6: Save record and return result.
	authResult := "declined"
	if resp.Approved {
		authResult = "approved"
	}

	_ = p.store.Save(ctx, ports.TransactionRecord{
		ID:         txID,
		MaskedPAN:  maskedPAN,
		Amount:     amount,
		Currency:   currency,
		AuthResult: authResult,
		AuthCode:   resp.AuthCode,
		Timestamp:  time.Now(),
	})

	p.metrics.RecordTransaction(ctx, authResult, time.Since(start).Seconds())

	p.logger.Info(ctx, "transaction completed",
		"txID", txID,
		"maskedPAN", maskedPAN,
		"result", authResult,
	)

	return &ports.TransactionResult{
		ID:        txID,
		Approved:  resp.Approved,
		Reason:    resp.ResponseCode,
		MaskedPAN: maskedPAN,
		AuthCode:  resp.AuthCode,
	}, nil
}
