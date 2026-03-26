package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jhemyson/emv-processor/internal/payment/entity"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
	"github.com/jhemyson/emv-processor/pkg/masker"
	"github.com/jhemyson/emv-processor/pkg/retry"
)

var _ TransactionProcessor = (*ProcessTransactionUseCase)(nil)

const (
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 3
)

// ProcessTransactionUseCase orchestrates the 6-step EMV transaction flow.
type ProcessTransactionUseCase struct {
	cardReader CardReader
	validator  CardValidator
	gateway    Gateway
	store      TransactionWriter
	masker     masker.Masker
	logger     observability.Logger
	tracer     observability.Tracer
	metrics    observability.MetricsRecorder
	timeout    time.Duration
	maxRetries int
}

// Option configures optional ProcessTransactionUseCase parameters.
type Option func(*ProcessTransactionUseCase)

// WithTimeout sets the per-attempt gateway timeout.
func WithTimeout(d time.Duration) Option {
	return func(uc *ProcessTransactionUseCase) { uc.timeout = d }
}

// WithMaxRetries sets the maximum gateway retry attempts.
func WithMaxRetries(n int) Option {
	return func(uc *ProcessTransactionUseCase) { uc.maxRetries = n }
}

func totalRetryBudget(perAttempt time.Duration, maxAttempts int) time.Duration {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	budget := perAttempt * time.Duration(maxAttempts)
	for attempt := 1; attempt < maxAttempts; attempt++ {
		budget += time.Duration(attempt) * time.Second
	}

	return budget
}

// NewProcessTransactionUseCase creates the use case with all dependencies.
func NewProcessTransactionUseCase(
	cardReader CardReader,
	validator CardValidator,
	gateway Gateway,
	store TransactionWriter,
	m masker.Masker,
	logger observability.Logger,
	tracer observability.Tracer,
	metrics observability.MetricsRecorder,
	opts ...Option,
) *ProcessTransactionUseCase {
	uc := &ProcessTransactionUseCase{
		cardReader: cardReader,
		validator:  validator,
		gateway:    gateway,
		store:      store,
		masker:     m,
		logger:     logger,
		tracer:     tracer,
		metrics:    metrics,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
	}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

// Process executes the 6-step EMV transaction flow.
func (uc *ProcessTransactionUseCase) Process(ctx context.Context, tlvData []byte, amount int64, currency string) (*entity.TransactionResult, error) {
	start := time.Now()
	ctx, span := uc.tracer.StartSpan(ctx, "payment.ProcessTransaction")
	defer span.End()
	span.SetAttribute("payment.currency", currency)

	// Step 1: Parse TLV.
	readCtx, readSpan := uc.tracer.StartSpan(ctx, "payment.ReadCard")
	cardData, err := uc.cardReader.ReadCard(tlvData)
	readSpan.End()
	if err != nil {
		span.SetError(err)
		uc.logger.Error(ctx, "failed to parse TLV data", "error", err)
		return nil, fmt.Errorf("parse TLV: %w", err)
	}

	// Mask PAN immediately.
	maskedPAN := uc.masker.Mask(cardData.PAN)
	txID := uuid.New().String()

	// Step 2: Validate card.
	validateCtx, validateSpan := uc.tracer.StartSpan(readCtx, "payment.ValidateCard")
	if err := uc.validator.ValidateCard(validateCtx, cardData); err != nil {
		validateSpan.SetError(err)
		validateSpan.End()
		span.SetError(err)
		uc.logger.Warn(ctx, "card validation failed", "maskedPAN", maskedPAN, "error", err)
		uc.metrics.RecordValidationError(ctx, "card_validation")

		if saveErr := uc.store.Save(ctx, entity.TransactionRecord{
			ID:          txID,
			MaskedPAN:   maskedPAN,
			Amount:      amount,
			Currency:    currency,
			AuthResult:  "validation_error",
			ErrorDetail: err.Error(),
			Timestamp:   time.Now(),
		}); saveErr != nil {
			uc.logger.Error(ctx, "failed to save transaction record", "txID", txID, "saveError", saveErr)
			return nil, fmt.Errorf("save transaction record: %w", saveErr)
		}

		uc.metrics.RecordTransaction(ctx, "validation_error", time.Since(start).Seconds())
		span.SetAttribute("payment.result", "validation_error")
		return nil, fmt.Errorf("card validation: %w", err)
	}
	validateSpan.End()

	// Step 3: Build AuthRequest.
	req := entity.AuthRequest{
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

	// Step 4: Gateway authorize with retries.
	var resp entity.AuthResponse
	var gatewayErr error
	attempt := 0

	retrier := retry.New(
		retry.WithMaxAttempts(uc.maxRetries),
		retry.WithBudget(totalRetryBudget(uc.timeout, uc.maxRetries)),
	)

	gatewayErr = retrier.Do(ctx, func() error {
		attempt++
		uc.metrics.RecordRetryAttempt(ctx, "attempted")
		timeoutCtx, cancel := context.WithTimeout(ctx, uc.timeout)
		resp, gatewayErr = uc.gateway.Authorize(timeoutCtx, req)
		cancel()

		if gatewayErr != nil {
			uc.metrics.RecordRetryAttempt(ctx, "failed")
			uc.logger.Warn(ctx, "gateway attempt failed",
				"attempt", attempt,
				"maxRetries", uc.maxRetries,
				"maskedPAN", maskedPAN,
				"error", gatewayErr,
			)
		}

		return gatewayErr
	})

	if gatewayErr != nil {
		uc.metrics.RecordRetryAttempt(ctx, "exhausted")
		span.SetError(gatewayErr)
		uc.logger.Error(ctx, "all gateway retries exhausted", "maskedPAN", maskedPAN, "error", gatewayErr)

		if saveErr := uc.store.Save(ctx, entity.TransactionRecord{
			ID:          txID,
			MaskedPAN:   maskedPAN,
			Amount:      amount,
			Currency:    currency,
			AuthResult:  "communication_error",
			ErrorDetail: gatewayErr.Error(),
			Timestamp:   time.Now(),
		}); saveErr != nil {
			uc.logger.Error(ctx, "failed to save transaction record", "txID", txID, "saveError", saveErr)
			return nil, fmt.Errorf("save transaction record: %w", saveErr)
		}

		uc.metrics.RecordTransaction(ctx, "communication_error", time.Since(start).Seconds())
		span.SetAttribute("payment.result", "communication_error")
		return nil, fmt.Errorf("gateway authorization: %w", gatewayErr)
	}
	uc.metrics.RecordRetryAttempt(ctx, "succeeded")

	// Step 5: Save record.
	authResult := "declined"
	if resp.Approved {
		authResult = "approved"
	}

	if saveErr := uc.store.Save(ctx, entity.TransactionRecord{
		ID:         txID,
		MaskedPAN:  maskedPAN,
		Amount:     amount,
		Currency:   currency,
		AuthResult: authResult,
		AuthCode:   resp.AuthCode,
		Timestamp:  time.Now(),
	}); saveErr != nil {
		uc.logger.Error(ctx, "failed to save transaction record", "txID", txID, "saveError", saveErr)
		return nil, fmt.Errorf("save transaction record: %w", saveErr)
	}

	uc.metrics.RecordTransaction(ctx, authResult, time.Since(start).Seconds())
	span.SetAttribute("payment.result", authResult)

	uc.logger.Info(ctx, "transaction completed",
		"txID", txID,
		"maskedPAN", maskedPAN,
		"result", authResult,
	)

	// Step 6: Return result.
	return &entity.TransactionResult{
		ID:        txID,
		Approved:  resp.Approved,
		Reason:    resp.ResponseCode,
		MaskedPAN: maskedPAN,
		AuthCode:  resp.AuthCode,
	}, nil
}
