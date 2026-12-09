package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

const (
	question       = "How do I reset the library kiosk?"
	kioskAnswer    = "Open the kiosk menu and select Restart."
	renewalAnswer  = "Open My Loans and select Renew."
	traceID        = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	rootSpanID     = "1111111111111111"
	captureClockNS = int64(1_700_000_000_000_000_000)
)

type document struct {
	keywords string
	excerpt  string
}

var corpus = []document{
	{keywords: "reset library kiosk", excerpt: kioskAnswer},
	{keywords: "renew loan book", excerpt: renewalAnswer},
}

type span struct {
	TraceID      string `json:"traceId"`
	SpanID       string `json:"spanId"`
	ParentSpanID string `json:"parentSpanId,omitempty"`
	Name         string `json:"name"`
	Start        string `json:"startTimeUnixNano"`
	End          string `json:"endTimeUnixNano"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("rag", flag.ContinueOnError)
	flags.SetOutput(stderr)
	scenario := flags.String("scenario", "baseline", "baseline or skip-retrieval")
	output := flags.String("output", "", "new OTLP JSON output file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *output == "" {
		return errors.New("use --output to specify a new trace file with no positional arguments")
	}
	if *scenario != "baseline" && *scenario != "skip-retrieval" {
		return errors.New("--scenario must be baseline or skip-retrieval")
	}

	answer, spans := runPipeline(*scenario == "baseline")
	if err := writeTrace(*output, spans); err != nil {
		return err
	}
	_, err := fmt.Fprintln(stdout, answer)
	return err
}

func runPipeline(withRetrieval bool) (string, []span) {
	spans := []span{newSpan(rootSpanID, "", "rag.answer", 0, 30)}
	var context string
	if withRetrieval {
		context = retrieve(question)
		spans = append(spans, newSpan("2222222222222222", rootSpanID, "rag.retrieve", 1, 6))
	}
	answer := generate(context)
	spans = append(spans, newSpan("3333333333333333", rootSpanID, "rag.generate", 10, 20))
	return answer, spans
}

func retrieve(query string) string {
	words := make(map[string]bool)
	for _, word := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		words[word] = true
	}

	bestScore, excerpt := 0, ""
	for _, doc := range corpus {
		score := 0
		for _, keyword := range strings.Fields(doc.keywords) {
			if words[keyword] {
				score++
			}
		}
		if score > bestScore {
			bestScore, excerpt = score, doc.excerpt
		}
	}
	return excerpt
}

func generate(excerpt string) string {
	if excerpt == "" {
		// The canned fallback makes the bypass invisible in an answer-only check.
		return kioskAnswer
	}
	return excerpt
}

func newSpan(id, parent, name string, startMS, endMS int64) span {
	return span{
		TraceID: traceID, SpanID: id, ParentSpanID: parent, Name: name,
		Start: strconv.FormatInt(captureClockNS+startMS*1_000_000, 10),
		End:   strconv.FormatInt(captureClockNS+endMS*1_000_000, 10),
	}
}

func writeTrace(path string, spans []span) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create trace: %w", err)
	}
	trace := map[string]any{
		"resourceSpans": []any{map[string]any{
			"scopeSpans": []any{map[string]any{"spans": spans}},
		}},
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(trace), file.Close()); err != nil {
		return fmt.Errorf("write trace: %w", errors.Join(err, os.Remove(path)))
	}
	return nil
}
