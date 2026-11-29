// Package compare runs the shared trace comparison pipeline.
package compare

import (
	"fmt"
	"io"
	"time"

	"github.com/ArinF1/TraceDelta/internal/diff"
	"github.com/ArinF1/TraceDelta/internal/match"
	"github.com/ArinF1/TraceDelta/internal/model"
	"github.com/ArinF1/TraceDelta/internal/normalize"
	"github.com/ArinF1/TraceDelta/internal/otlp"
	"github.com/ArinF1/TraceDelta/internal/redact"
)

// DefaultDiffOptions is the policy shared by the CLI, Go API, and MCP.
func DefaultDiffOptions() diff.Options {
	return diff.Options{DurationThreshold: 0.20, DurationThresholdAbsolute: 10 * time.Millisecond}
}

type Options struct {
	Diff          diff.Options
	Normalization normalize.Options
	Redaction     redact.Options
	MaxInputBytes int64
	MaxSpans      int
}

// InputError retains the stage and input role so adapters can report failures
// without exposing parser details that might contain raw telemetry.
type InputError struct {
	Role  string
	Stage string
	Err   error
}

func (err *InputError) Error() string {
	input := "traces"
	if err.Stage == "redact" {
		input = "attributes"
	}
	return fmt.Sprintf("%s %s %s: %v", err.Stage, err.Role, input, err.Err)
}

func (err *InputError) Unwrap() error { return err.Err }

// Result contains ordered findings and the normalized matches that produced them.
type Result struct {
	Diff      diff.Result
	Matches   match.Result
	SpanKinds []string
}

// Snapshots prepares both inputs sequentially and returns findings and the
// matches that produced them. Matches contain only normalized, redacted data.
func Snapshots(baseline, candidate io.Reader, options Options) (Result, error) {
	left, err := prepare(baseline, "baseline", options)
	if err != nil {
		return Result{}, err
	}
	right, err := prepare(candidate, "candidate", options)
	if err != nil {
		return Result{}, err
	}
	traceMatches, err := match.Traces(left, right)
	if err != nil {
		return Result{}, fmt.Errorf("match traces: %w", err)
	}
	spanMatches, err := match.Spans(traceMatches)
	if err != nil {
		return Result{}, fmt.Errorf("match spans: %w", err)
	}
	result, kinds, err := diff.CompareWithSpanKinds(spanMatches, options.Diff)
	if err != nil {
		return Result{}, fmt.Errorf("compare traces: %w", err)
	}
	return Result{Diff: result, Matches: spanMatches, SpanKinds: kinds}, nil
}

func prepare(r io.Reader, role string, options Options) (model.NormalizedSnapshot, error) {
	var snapshot model.Snapshot
	var err error
	if options.MaxInputBytes == 0 && options.MaxSpans == 0 {
		snapshot, err = otlp.Parse(r)
	} else {
		snapshot, err = otlp.ParseWithLimits(r, options.MaxInputBytes, options.MaxSpans)
	}
	if err != nil {
		return model.NormalizedSnapshot{}, &InputError{role, "parse", err}
	}
	if options.MaxSpans > 0 && len(snapshot.Traces) == 0 {
		return model.NormalizedSnapshot{}, &InputError{role, "parse", fmt.Errorf("input contains no spans")}
	}
	snapshot, err = redact.Snapshot(snapshot, options.Redaction)
	if err != nil {
		return model.NormalizedSnapshot{}, &InputError{role, "redact", err}
	}
	normalized, err := normalize.Snapshot(snapshot, options.Normalization)
	if err != nil {
		return model.NormalizedSnapshot{}, &InputError{role, "normalize", err}
	}
	return normalized, nil
}
