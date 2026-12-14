package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/ArinF1/TraceDelta/examples/internal/checkout"
)

const (
	traceID    = "11111111111111111111111111111111"
	rootSpanID = "1111111111111111"
	startNano  = uint64(1_700_000_000_000_000_000)
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "example regression app: %v\n", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("regression-app", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	output := flags.String("output", "", "new OTLP JSON output file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *output == "" {
		return errors.New("--output is required")
	}

	data, err := renderScenario(exampleScenario())
	if err != nil {
		return err
	}
	file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("write output: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close output: %w", err)
	}
	return nil
}

func renderScenario(specs []checkout.Span) ([]byte, error) {
	return checkout.Encode(checkout.Trace{
		ID: traceID, Start: startNano, Service: "example-checkout",
		Scope: "tracedelta.example", Version: "0.1.0", Spans: specs,
	})
}
