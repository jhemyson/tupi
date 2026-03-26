package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jhemyson/emv-processor/cmd/cli/dto"
	paymentemv "github.com/jhemyson/emv-processor/internal/payment/emv"
	"github.com/jhemyson/emv-processor/pkg/emv/tlv"
	"github.com/jhemyson/emv-processor/pkg/encoding/bcd"
)

const (
	envCLIAmount       = "CLI_AMOUNT"
	envCLICurrency     = "CLI_CURRENCY"
	envCLICardDataHex  = "CLI_CARD_DATA_HEX"
	envCLICardScenario = "CLI_CARD_SCENARIO"
)

func buildProcessInput(now time.Time) (*dto.ProcessTransactionInput, error) {
	cardDataHex := strings.TrimSpace(os.Getenv(envCLICardDataHex))
	if cardDataHex == "" {
		tlvData, err := buildScenarioTLV(strings.TrimSpace(os.Getenv(envCLICardScenario)), now)
		if err != nil {
			return nil, err
		}
		cardDataHex = hex.EncodeToString(tlvData)
	}

	amount := strings.TrimSpace(os.Getenv(envCLIAmount))
	if amount == "" {
		amount = "100.00"
	}

	currency := strings.ToUpper(strings.TrimSpace(os.Getenv(envCLICurrency)))
	if currency == "" {
		currency = "BRL"
	}

	return &dto.ProcessTransactionInput{
		CardDataHex: cardDataHex,
		AmountStr:   amount,
		Currency:    currency,
	}, nil
}

func buildScenarioTLV(name string, now time.Time) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "default":
		return paymentemv.NewDefaultCard().TLVData(), nil
	case "expired":
		return paymentemv.NewCard("4111111111111111", now.AddDate(-1, 0, 0), defaultCVMResults()).TLVData(), nil
	case "invalid_luhn":
		return paymentemv.NewCard("4111111111111112", now.AddDate(1, 0, 0), defaultCVMResults()).TLVData(), nil
	case "unsupported_cvm":
		return paymentemv.NewCard("4111111111111111", now.AddDate(1, 0, 0), [3]byte{0x00, 0x03, 0x02}).TLVData(), nil
	case "missing_pan":
		parser := tlv.NewParser()
		cvm := defaultCVMResults()
		data, err := parser.Encode([]tlv.Element{
			{Tag: []byte{0x5F, 0x24}, Value: bcd.ExpiryToBCD(now.AddDate(1, 0, 0))},
			{Tag: []byte{0x9F, 0x34}, Value: cvm[:]},
		})
		if err != nil {
			return nil, fmt.Errorf("encode missing_pan TLV: %w", err)
		}
		return data, nil
	case "malformed_tlv":
		return []byte{0x5A, 0x08, 0x12, 0x34, 0x56}, nil
	default:
		return nil, fmt.Errorf("unsupported CLI_CARD_SCENARIO %q", name)
	}
}

func defaultCVMResults() [3]byte {
	return [3]byte{0x1F, 0x03, 0x02}
}
