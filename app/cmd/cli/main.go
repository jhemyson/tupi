package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jhemyson/emv-processor/cmd/cli/dto"
	"github.com/jhemyson/emv-processor/config"
	"github.com/jhemyson/emv-processor/internal/container"
)

func main() {
	os.Exit(run())
}

func run() (exitCode int) {
	cfg := config.Load()

	ctr, err := container.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize: %v\n", err)
		return 1
	}
	defer func() {
		if closeErr := ctr.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "failed to shutdown: %v\n", closeErr)
			if exitCode == 0 {
				exitCode = 1
			}
		}
	}()

	input, err := buildProcessInput(time.Now())
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid scenario: %v\n", err)
		return 1
	}

	if err := input.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid input: %v\n", err)
		return 1
	}

	tlvData, err := hex.DecodeString(input.CardDataHex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid card data hex: %v\n", err)
		return 1
	}

	amount, err := input.ParseAmount()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid amount: %v\n", err)
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	result, err := ctr.Processor.Process(ctx, tlvData, amount, input.Currency)
	if err != nil {
		fmt.Fprintf(os.Stderr, "transaction error: %v\n", err)
		return 1
	}

	output := dto.NewProcessTransactionOutput(result)
	fmt.Println(output)
	return 0
}
