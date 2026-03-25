package entity

import (
	"errors"
	"testing"
	"time"

	sharederrors "github.com/jhemyson/emv-processor/internal/shared/errors"
)

func TestCardDataValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		card    CardData
		wantErr bool
	}{
		{
			name:    "valid card data",
			card:    CardData{PAN: "4111111111111111", ExpiryDate: time.Now().Add(24 * time.Hour)},
			wantErr: false,
		},
		{
			name:    "missing PAN",
			card:    CardData{ExpiryDate: time.Now()},
			wantErr: true,
		},
		{
			name:    "missing expiry",
			card:    CardData{PAN: "4111111111111111"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.card.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CardData.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("CardData.Validate() error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestAuthRequestValidate(t *testing.T) {
	t.Parallel()

	valid := AuthRequest{
		TransactionID: "tx-001",
		MaskedPAN:     "411111******1111",
		Amount:        100.00,
		Currency:      "BRL",
		CVMMethod:     0x1F,
	}

	tests := []struct {
		name    string
		modify  func(AuthRequest) AuthRequest
		wantErr bool
	}{
		{
			name:    "valid request",
			modify:  func(r AuthRequest) AuthRequest { return r },
			wantErr: false,
		},
		{
			name:    "missing transaction ID",
			modify:  func(r AuthRequest) AuthRequest { r.TransactionID = ""; return r },
			wantErr: true,
		},
		{
			name:    "missing masked PAN",
			modify:  func(r AuthRequest) AuthRequest { r.MaskedPAN = ""; return r },
			wantErr: true,
		},
		{
			name:    "full PAN without asterisks",
			modify:  func(r AuthRequest) AuthRequest { r.MaskedPAN = "4111111111111111"; return r },
			wantErr: true,
		},
		{
			name:    "zero amount",
			modify:  func(r AuthRequest) AuthRequest { r.Amount = 0; return r },
			wantErr: true,
		},
		{
			name:    "negative amount",
			modify:  func(r AuthRequest) AuthRequest { r.Amount = -10; return r },
			wantErr: true,
		},
		{
			name:    "invalid currency length",
			modify:  func(r AuthRequest) AuthRequest { r.Currency = "US"; return r },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := tt.modify(valid)
			err := req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("AuthRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("AuthRequest.Validate() error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestAuthResponseValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		resp    AuthResponse
		wantErr bool
	}{
		{
			name:    "valid response",
			resp:    AuthResponse{Approved: true, ResponseCode: "00", AuthCode: "ABC123"},
			wantErr: false,
		},
		{
			name:    "missing response code",
			resp:    AuthResponse{Approved: true},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.resp.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("AuthResponse.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("AuthResponse.Validate() error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestTransactionRecordValidate(t *testing.T) {
	t.Parallel()

	valid := TransactionRecord{
		ID:         "tx-001",
		MaskedPAN:  "411111******1111",
		Amount:     100.00,
		Currency:   "BRL",
		AuthResult: "approved",
		Timestamp:  time.Now(),
	}

	tests := []struct {
		name    string
		modify  func(TransactionRecord) TransactionRecord
		wantErr bool
	}{
		{
			name:    "valid record",
			modify:  func(r TransactionRecord) TransactionRecord { return r },
			wantErr: false,
		},
		{
			name:    "missing ID",
			modify:  func(r TransactionRecord) TransactionRecord { r.ID = ""; return r },
			wantErr: true,
		},
		{
			name:    "missing masked PAN",
			modify:  func(r TransactionRecord) TransactionRecord { r.MaskedPAN = ""; return r },
			wantErr: true,
		},
		{
			name:    "full PAN without asterisks",
			modify:  func(r TransactionRecord) TransactionRecord { r.MaskedPAN = "4111111111111111"; return r },
			wantErr: true,
		},
		{
			name:    "zero amount",
			modify:  func(r TransactionRecord) TransactionRecord { r.Amount = 0; return r },
			wantErr: true,
		},
		{
			name:    "missing auth result",
			modify:  func(r TransactionRecord) TransactionRecord { r.AuthResult = ""; return r },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := tt.modify(valid)
			err := rec.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("TransactionRecord.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("TransactionRecord.Validate() error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestTransactionResultValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		result  TransactionResult
		wantErr bool
	}{
		{
			name:    "valid result",
			result:  TransactionResult{ID: "tx-001", MaskedPAN: "411111******1111"},
			wantErr: false,
		},
		{
			name:    "missing ID",
			result:  TransactionResult{MaskedPAN: "411111******1111"},
			wantErr: true,
		},
		{
			name:    "missing masked PAN",
			result:  TransactionResult{ID: "tx-001"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.result.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("TransactionResult.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("TransactionResult.Validate() error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestSentinelErrors(t *testing.T) {
	t.Parallel()

	t.Run("validation errors wrap shared ErrValidation", func(t *testing.T) {
		t.Parallel()
		validationErrors := []error{ErrInvalidPAN, ErrLuhnFailed, ErrExpiredCard, ErrUnsupportedCVM}
		for _, err := range validationErrors {
			if !errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("expected %v to wrap ErrValidation", err)
			}
		}
	})

	t.Run("EMV errors are distinct", func(t *testing.T) {
		t.Parallel()
		if errors.Is(ErrMalformedTLV, sharederrors.ErrValidation) {
			t.Error("ErrMalformedTLV should not wrap ErrValidation")
		}
		if errors.Is(ErrInvalidTag, sharederrors.ErrValidation) {
			t.Error("ErrInvalidTag should not wrap ErrValidation")
		}
	})

	t.Run("gateway errors are distinct", func(t *testing.T) {
		t.Parallel()
		gatewayErrors := []error{ErrGatewayTimeout, ErrGatewayUnavailable, ErrTransactionFailed}
		for _, err := range gatewayErrors {
			if errors.Is(err, sharederrors.ErrValidation) {
				t.Errorf("expected %v to NOT wrap ErrValidation", err)
			}
		}
	})
}
