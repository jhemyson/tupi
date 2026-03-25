package validator

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExpiryValidator_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name       string
		expiryDate time.Time
		wantErr    error
	}{
		{
			name:       "future date 1 year from now returns no error",
			expiryDate: now.AddDate(1, 0, 0),
			wantErr:    nil,
		},
		{
			name:       "past date 1 year ago returns ErrExpiredCard",
			expiryDate: now.AddDate(-1, 0, 0),
			wantErr:    ErrExpiredCard,
		},
		{
			name:       "current month returns no error",
			expiryDate: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC),
			wantErr:    nil,
		},
		{
			name:       "last day of current month returns no error",
			expiryDate: time.Date(now.Year(), now.Month(), 28, 0, 0, 0, 0, time.UTC),
			wantErr:    nil,
		},
		{
			name:       "previous month returns ErrExpiredCard",
			expiryDate: time.Date(now.Year(), now.Month()-1, 15, 0, 0, 0, 0, time.UTC),
			wantErr:    ErrExpiredCard,
		},
	}

	v := NewExpiryValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := v.Validate(context.Background(), tt.expiryDate)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error %v, got nil", tt.wantErr)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestDecodeExpiryDate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    []byte
		want    time.Time
		wantErr bool
	}{
		{
			name:    "valid BCD YYMMDD 250315 decodes correctly",
			data:    []byte{0x25, 0x03, 0x15},
			want:    time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "valid BCD YYMMDD 301231 decodes correctly",
			data:    []byte{0x30, 0x12, 0x31},
			want:    time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "invalid length 2 bytes returns error",
			data:    []byte{0x25, 0x03},
			wantErr: true,
		},
		{
			name:    "invalid length 4 bytes returns error",
			data:    []byte{0x25, 0x03, 0x15, 0x00},
			wantErr: true,
		},
		{
			name:    "invalid month 0 returns error",
			data:    []byte{0x25, 0x00, 0x15},
			wantErr: true,
		},
		{
			name:    "invalid month 13 returns error",
			data:    []byte{0x25, 0x13, 0x15},
			wantErr: true,
		},
		{
			name:    "invalid day 0 returns error",
			data:    []byte{0x25, 0x03, 0x00},
			wantErr: true,
		},
		{
			name:    "invalid day 32 returns error",
			data:    []byte{0x25, 0x03, 0x32},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeExpiryDate(tt.data)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if !got.Equal(tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
