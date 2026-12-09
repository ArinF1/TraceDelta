// Package tracedelta provides the public API for local trace comparison.
package tracedelta

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ArinF1/TraceDelta/internal/compare"
	"github.com/ArinF1/TraceDelta/internal/diff"
	"github.com/ArinF1/TraceDelta/internal/normalize"
	"github.com/ArinF1/TraceDelta/internal/redact"
	"github.com/ArinF1/TraceDelta/internal/report"
)

const (
	// DefaultMaxInputBytes is the default maximum size of each input stream.
	DefaultMaxInputBytes int64 = 32 << 20
	// DefaultMaxSpans is the default maximum aggregate span count in each input.
	DefaultMaxSpans = 10_000
	// DefaultMaxParentDepth is the default maximum parent links in one trace.
	DefaultMaxParentDepth = 1_024
)

// NormalizationOptions controls the deterministic projection applied before
// matching.
type NormalizationOptions struct {
	// DurationBucket floors span durations to this width. Zero preserves exact
	// durations. This is separate from the relative regression threshold.
	DurationBucket time.Duration
}

// Limits bounds the resources accepted from each untrusted input. Zero values
// use the documented defaults; positive values explicitly adjust the bounds.
type Limits struct {
	// MaxInputBytes is the maximum encoded size of one baseline or candidate.
	MaxInputBytes int64
	// MaxSpans is the maximum aggregate span count in one input.
	MaxSpans int
	// MaxParentDepth is the maximum number of parent links in one trace.
	MaxParentDepth int
}

// Options controls comparison behavior.
type Options struct {
	// DurationThreshold is a relative ratio, where 0.20 means a 20% increase.
	DurationThreshold float64
	// DurationThresholdAbsolute is the minimum absolute increase required in
	// addition to DurationThreshold.
	DurationThresholdAbsolute time.Duration
	// Normalization controls deterministic pre-match normalization.
	Normalization NormalizationOptions
	// RedactedAttributeKeys adds case-insensitive attribute keys to the built-in
	// credential and personal-data deny rules. Denied keys are removed before
	// normalization and always override the fixed safe matching set.
	RedactedAttributeKeys []string
	// Limits bounds each untrusted input before matching work begins.
	Limits Limits
}

// DefaultOptions returns the documented stable comparison defaults.
func DefaultOptions() Options {
	policy := compare.DefaultDiffOptions()
	return Options{
		DurationThreshold:         policy.DurationThreshold,
		DurationThresholdAbsolute: policy.DurationThresholdAbsolute,
		Limits: Limits{
			MaxInputBytes:  DefaultMaxInputBytes,
			MaxSpans:       DefaultMaxSpans,
			MaxParentDepth: DefaultMaxParentDepth,
		},
	}
}

// ChangeKind classifies a reportable behavioral change.
type ChangeKind string

const (
	// ChangeKindAdded identifies a candidate-only span.
	ChangeKindAdded ChangeKind = "ADDED"
	// ChangeKindRemoved identifies a baseline-only span.
	ChangeKindRemoved ChangeKind = "REMOVED"
	// ChangeKindChanged identifies a changed field on a matched span.
	ChangeKindChanged ChangeKind = "CHANGED"
)

// ChangeField identifies the matched-span property that changed.
type ChangeField string

const (
	// ChangeFieldNone is used for added and removed spans.
	ChangeFieldNone ChangeField = ""
	// ChangeFieldStatus identifies an OpenTelemetry status-code change.
	ChangeFieldStatus ChangeField = "status"
	// ChangeFieldErrorType identifies a changed safe error.type value while
	// both matched spans have ERROR status.
	ChangeFieldErrorType ChangeField = "error.type"
	// ChangeFieldDuration identifies a candidate duration increase that meets
	// both configured thresholds.
	ChangeFieldDuration ChangeField = "duration"
)

// Change is one deterministic, reportable behavioral change.
type Change struct {
	// Kind classifies the change as added, removed, or changed.
	Kind ChangeKind
	// Field identifies the changed property, or ChangeFieldNone for additions
	// and removals.
	Field ChangeField
	// SpanName and ServiceName are the safe normalized span identity.
	SpanName string
	// ServiceName may be empty when the input omits service.name.
	ServiceName string
	// Occurrence is the zero-based deterministic occurrence within this
	// comparison, not a durable identifier across unrelated reports.
	Occurrence int
	// Before and After contain the formatted evidence for changed fields.
	Before string
	After  string
	// BeforePresent and AfterPresent distinguish absent evidence from a
	// present empty value. Added and removed changes have no such evidence.
	BeforePresent bool
	AfterPresent  bool
	// DurationThresholdRelative and DurationThresholdAbsolute are populated
	// only for duration findings.
	DurationThresholdRelative float64
	DurationThresholdAbsolute time.Duration
}

// Comparison is the result of comparing two trace snapshots.
type Comparison struct {
	// Changes contains every finding in deterministic report order.
	Changes []Change
	// AddedSpans and RemovedSpans count unmatched spans on each side.
	AddedSpans   int
	RemovedSpans int
	// ChangedSpans counts matched spans with one or more findings.
	ChangedSpans int
}

// HasDifferences reports whether the comparison found a meaningful change.
func (comparison Comparison) HasDifferences() bool {
	return len(comparison.Changes) > 0
}

// Compare parses and compares two streams in TraceDelta's documented OTLP JSON subset.
func Compare(baseline, candidate io.Reader, options Options) (Comparison, error) {
	limits, err := resolveLimits(options.Limits)
	if err != nil {
		return Comparison{}, err
	}

	result, _, err := compare.Snapshots(baseline, candidate, compare.Options{
		Diff: diff.Options{
			DurationThreshold:         options.DurationThreshold,
			DurationThresholdAbsolute: options.DurationThresholdAbsolute,
		},
		Normalization: normalize.Options{
			DurationBucket: options.Normalization.DurationBucket,
			MaxParentDepth: limits.MaxParentDepth,
		},
		Redaction:     redact.Options{AdditionalKeys: options.RedactedAttributeKeys},
		MaxInputBytes: limits.MaxInputBytes,
		MaxSpans:      limits.MaxSpans,
	})
	if err != nil {
		return Comparison{}, err
	}
	return fromDiffResult(result), nil
}

func resolveLimits(limits Limits) (Limits, error) {
	if limits.MaxInputBytes < 0 {
		return Limits{}, fmt.Errorf("maximum input bytes must be non-negative")
	}
	if limits.MaxSpans < 0 {
		return Limits{}, fmt.Errorf("maximum span count must be non-negative")
	}
	if limits.MaxParentDepth < 0 {
		return Limits{}, fmt.Errorf("maximum parent depth must be non-negative")
	}
	if limits.MaxInputBytes == 0 {
		limits.MaxInputBytes = DefaultMaxInputBytes
	}
	if limits.MaxSpans == 0 {
		limits.MaxSpans = DefaultMaxSpans
	}
	if limits.MaxParentDepth == 0 {
		limits.MaxParentDepth = DefaultMaxParentDepth
	}
	return limits, nil
}

func fromDiffResult(result diff.Result) Comparison {
	var changes []Change
	if result.Changes != nil {
		changes = make([]Change, len(result.Changes))
	}
	for index, change := range result.Changes {
		changes[index] = Change{
			Kind:                      ChangeKind(change.Kind),
			Field:                     ChangeField(change.Field),
			SpanName:                  change.SpanName,
			ServiceName:               change.ServiceName,
			Occurrence:                change.Occurrence,
			Before:                    change.Before,
			After:                     change.After,
			BeforePresent:             change.BeforePresent,
			AfterPresent:              change.AfterPresent,
			DurationThresholdRelative: change.DurationThresholdRelative,
			DurationThresholdAbsolute: change.DurationThresholdAbsolute,
		}
	}
	return Comparison{
		Changes:      changes,
		AddedSpans:   result.AddedSpans,
		RemovedSpans: result.RemovedSpans,
		ChangedSpans: result.ChangedSpans,
	}
}

func (comparison Comparison) diffResult() diff.Result {
	var changes []diff.Change
	if comparison.Changes != nil {
		changes = make([]diff.Change, len(comparison.Changes))
	}
	for index, change := range comparison.Changes {
		changes[index] = diff.Change{
			Kind:                      diff.Kind(change.Kind),
			Field:                     diff.Field(change.Field),
			SpanName:                  change.SpanName,
			ServiceName:               change.ServiceName,
			Occurrence:                change.Occurrence,
			Before:                    change.Before,
			After:                     change.After,
			BeforePresent:             change.BeforePresent,
			AfterPresent:              change.AfterPresent,
			DurationThresholdRelative: change.DurationThresholdRelative,
			DurationThresholdAbsolute: change.DurationThresholdAbsolute,
		}
	}
	return diff.Result{
		Changes:      changes,
		AddedSpans:   comparison.AddedSpans,
		RemovedSpans: comparison.RemovedSpans,
		ChangedSpans: comparison.ChangedSpans,
	}
}

// CompareFiles opens and compares two local files in the documented OTLP JSON subset.
func CompareFiles(baselinePath, candidatePath string, options Options) (Comparison, error) {
	baseline, err := os.Open(baselinePath)
	if err != nil {
		return Comparison{}, fmt.Errorf("open baseline %q: %w", baselinePath, err)
	}
	defer func() { _ = baseline.Close() }()

	candidate, err := os.Open(candidatePath)
	if err != nil {
		return Comparison{}, fmt.Errorf("open candidate %q: %w", candidatePath, err)
	}
	defer func() { _ = candidate.Close() }()

	return Compare(baseline, candidate, options)
}

// WriteText writes a human-readable comparison report.
func WriteText(w io.Writer, comparison Comparison, baselinePath, candidatePath string) error {
	return report.WriteText(w, comparison.diffResult(), report.Metadata{
		BaselinePath:  baselinePath,
		CandidatePath: candidatePath,
	})
}

// WriteJSON writes the schema-versioned machine-readable comparison report.
func WriteJSON(w io.Writer, comparison Comparison, baselinePath, candidatePath string) error {
	return report.WriteJSON(w, comparison.diffResult(), report.Metadata{
		BaselinePath:  baselinePath,
		CandidatePath: candidatePath,
	})
}

// WriteHTML writes the self-contained offline comparison report.
func WriteHTML(w io.Writer, comparison Comparison, baselinePath, candidatePath string) error {
	return report.WriteHTML(w, comparison.diffResult(), report.Metadata{
		BaselinePath:  baselinePath,
		CandidatePath: candidatePath,
	})
}
