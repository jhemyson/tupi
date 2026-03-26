package main

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/jhemyson/emv-processor/internal/payment/infra/cardreader"
)

func TestBuildProcessInputDefaults(t *testing.T) {
	input, err := buildProcessInput(time.Date(2026, 3, 25, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("buildProcessInput returned error: %v", err)
	}

	if input.AmountStr != "100.00" {
		t.Fatalf("AmountStr = %q, want %q", input.AmountStr, "100.00")
	}
	if input.Currency != "BRL" {
		t.Fatalf("Currency = %q, want %q", input.Currency, "BRL")
	}
	if _, err := hex.DecodeString(input.CardDataHex); err != nil {
		t.Fatalf("CardDataHex is not valid hex: %v", err)
	}
}

func TestBuildProcessInputUsesRawHexOverride(t *testing.T) {
	t.Setenv(envCLICardDataHex, "5a021234")
	t.Setenv(envCLICardScenario, "invalid_luhn")

	input, err := buildProcessInput(time.Now())
	if err != nil {
		t.Fatalf("buildProcessInput returned error: %v", err)
	}

	if input.CardDataHex != "5a021234" {
		t.Fatalf("CardDataHex = %q, want raw override", input.CardDataHex)
	}
}

func TestBuildScenarioTLVExpired(t *testing.T) {
	now := time.Date(2026, 3, 25, 12, 0, 0, 0, time.UTC)
	data, err := buildScenarioTLV("expired", now)
	if err != nil {
		t.Fatalf("buildScenarioTLV returned error: %v", err)
	}

	card, err := cardreader.NewReader().ReadCard(data)
	if err != nil {
		t.Fatalf("ReadCard returned error: %v", err)
	}
	if !card.ExpiryDate.Before(now) {
		t.Fatalf("ExpiryDate = %v, want before %v", card.ExpiryDate, now)
	}
}

func TestBuildScenarioTLVUnknown(t *testing.T) {
	if _, err := buildScenarioTLV("does-not-exist", time.Now()); err == nil {
		t.Fatal("expected error for unsupported scenario")
	}
}
