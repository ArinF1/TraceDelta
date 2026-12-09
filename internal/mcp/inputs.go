package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/ArinF1/TraceDelta/internal/compare"
	"github.com/ArinF1/TraceDelta/internal/diff"
	"github.com/ArinF1/TraceDelta/internal/match"
	"github.com/ArinF1/TraceDelta/internal/normalize"
	"github.com/ArinF1/TraceDelta/internal/otlp"
)

type comparisonInput struct {
	BaselinePath        string   `json:"baseline_path" jsonschema:"Path to the local baseline OTLP JSON or JSONL file. Prefer an absolute path."`
	CandidatePath       string   `json:"candidate_path" jsonschema:"Path to the local candidate OTLP JSON or JSONL file. Prefer an absolute path."`
	DurationPercent     *float64 `json:"duration_threshold_percent,omitempty" jsonschema:"Non-negative minimum percentage increase (20 means 20 percent). Defaults to 20. Both latency thresholds must be met."`
	DurationAbsolute    string   `json:"duration_threshold_absolute,omitempty" jsonschema:"Non-negative minimum absolute increase as a Go duration such as 10ms or 0s. Defaults to 10ms."`
	RedactionConfigPath string   `json:"redaction_config_path,omitempty" jsonschema:"Optional local JSON file containing additional denylisted attribute keys in redact_attribute_keys. Built-in redaction is always applied."`
}

func compareFiles(ctx context.Context, input comparisonInput) (diff.Result, match.Result, error) {
	if err := ctx.Err(); err != nil {
		return diff.Result{}, match.Result{}, err
	}
	options, err := input.options()
	if err != nil {
		return diff.Result{}, match.Result{}, err
	}
	baseline, err := openInput(input.BaselinePath, "baseline_path")
	if err != nil {
		return diff.Result{}, match.Result{}, err
	}
	defer func() { _ = baseline.Close() }()
	candidate, err := openInput(input.CandidatePath, "candidate_path")
	if err != nil {
		return diff.Result{}, match.Result{}, err
	}
	defer func() { _ = candidate.Close() }()
	result, matches, err := compare.Snapshots(baseline, candidate, options)
	if err != nil {
		return diff.Result{}, match.Result{}, safeComparisonError(err)
	}
	return result, matches, ctx.Err()
}

func (input comparisonInput) options() (compare.Options, error) {
	options := compare.Options{
		Diff:          compare.DefaultDiffOptions(),
		Normalization: normalize.Options{MaxParentDepth: normalize.DefaultMaxParentDepth},
		MaxInputBytes: otlp.DefaultMaxInputBytes,
		MaxSpans:      otlp.DefaultMaxSpans,
	}
	if input.DurationPercent != nil {
		percent := *input.DurationPercent
		if percent < 0 || math.IsNaN(percent) || math.IsInf(percent, 0) {
			return compare.Options{}, errors.New("duration_threshold_percent must be a finite, non-negative number")
		}
		options.Diff.DurationThreshold = percent / 100
	}
	if input.DurationAbsolute != "" {
		duration, err := time.ParseDuration(strings.TrimSpace(input.DurationAbsolute))
		if err != nil || duration < 0 {
			return compare.Options{}, errors.New("duration_threshold_absolute must be a non-negative duration such as 10ms")
		}
		options.Diff.DurationThresholdAbsolute = duration
	}
	if input.RedactionConfigPath != "" {
		keys, err := readRedactionConfig(input.RedactionConfigPath)
		if err != nil {
			return compare.Options{}, err
		}
		options.Redaction.AdditionalKeys = keys
	}
	return options, nil
}

func readRedactionConfig(path string) ([]string, error) {
	file, err := openInput(path, "redaction_config_path")
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	const maxConfigBytes = 64 << 10
	data, err := io.ReadAll(io.LimitReader(file, maxConfigBytes+1))
	if err != nil || len(data) > maxConfigBytes {
		return nil, errors.New("redaction_config_path must be readable and at most 64 KiB")
	}
	var config struct {
		Keys []string `json:"redact_attribute_keys"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil || config.Keys == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("redaction_config_path must contain a single JSON object with a redact_attribute_keys array of strings")
	}
	for _, key := range config.Keys {
		if strings.TrimSpace(key) == "" {
			return nil, errors.New("redact_attribute_keys must contain only non-empty strings")
		}
	}
	return config.Keys, nil
}

func openInput(path, parameter string) (*os.File, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%s must be a non-empty file path", parameter)
	}
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("%s file was not found; verify the local path", parameter)
	case err != nil:
		return nil, fmt.Errorf("%s cannot be accessed; verify the local path and permissions", parameter)
	case !info.Mode().IsRegular():
		return nil, fmt.Errorf("%s must refer to a regular file", parameter)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be opened; verify the local path and permissions", parameter)
	}
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, fmt.Errorf("%s must refer to a readable regular file", parameter)
	}
	return file, nil
}

func safeComparisonError(err error) error {
	var inputErr *compare.InputError
	var traceAmbiguity *match.AmbiguityError
	var spanAmbiguity *match.SpanAmbiguityError
	switch {
	case errors.As(err, &inputErr):
		switch inputErr.Stage {
		case "parse":
			return fmt.Errorf("%s_path must contain a valid, non-empty OTLP JSON or JSONL trace within the 32 MiB and 10,000-span limits", inputErr.Role)
		case "normalize":
			return fmt.Errorf("%s_path has invalid span relationships; check for parent cycles or chains longer than 1,024 links", inputErr.Role)
		case "redact":
			return fmt.Errorf("could not redact %s attributes; check redaction_config_path", inputErr.Role)
		}
	case errors.As(err, &traceAmbiguity), errors.As(err, &spanAmbiguity):
		return fmt.Errorf("%w; compare smaller captures with distinguishable operations", err)
	}
	return errors.New("trace comparison failed; verify the captures and latency thresholds")
}
