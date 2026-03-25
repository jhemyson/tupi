package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jhemyson/emv-processor/cmd/cli/dto"
	"github.com/jhemyson/emv-processor/config"
	"github.com/jhemyson/emv-processor/internal/container"
	"github.com/jhemyson/emv-processor/internal/payment/infra"
)

func main() {
	cfg := config.Load()

	ctr, err := container.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize: %v\n", err)
		os.Exit(1)
	}
	defer ctr.Close()

	card := infra.NewDefaultCard()
	tlvData := card.TLVData()

	input := &dto.ProcessTransactionInput{
		CardDataHex: hex.EncodeToString(tlvData),
		AmountStr:   "100.00",
		Currency:    "BRL",
	}

	if err := input.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid input: %v\n", err)
		os.Exit(1)
	}

	amount, err := input.ParseAmount()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid amount: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	result, err := ctr.Processor.Process(ctx, tlvData, amount, input.Currency)
	if err != nil {
		fmt.Fprintf(os.Stderr, "transaction error: %v\n", err)
		os.Exit(1)
	}

	output := dto.NewProcessTransactionOutput(result)
	fmt.Println(output)
}
