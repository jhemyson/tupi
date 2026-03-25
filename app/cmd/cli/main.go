package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jhemyson/emv-processor/cmd/cli/dto"
	"github.com/jhemyson/emv-processor/internal/config"
	"github.com/jhemyson/emv-processor/internal/container"
	"github.com/jhemyson/emv-processor/internal/domain/emv"
)

func main() {
	cfg := config.Load()

	ctr, err := container.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize: %v\n", err)
		os.Exit(1)
	}
	defer ctr.Close()

	card := emv.NewDefaultCard()
	tlvData := card.TLVData()

	input := &dto.ProcessTransactionInput{
		CardDataHex: hex.EncodeToString(tlvData),
		Amount:      100.00,
		Currency:    "BRL",
	}

	if err := input.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid input: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	result, err := ctr.Processor.Process(ctx, tlvData, input.Amount, input.Currency)
	if err != nil {
		fmt.Fprintf(os.Stderr, "transaction error: %v\n", err)
		os.Exit(1)
	}

	output := dto.NewProcessTransactionOutput(result)
	fmt.Println(output)
}
