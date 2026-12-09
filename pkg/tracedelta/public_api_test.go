package tracedelta_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ArinF1/TraceDelta/pkg/tracedelta"
)

func TestV1PublicComparisonContract(t *testing.T) {
	comparison := tracedelta.Comparison{
		Changes: []tracedelta.Change{{
			Kind:                      tracedelta.ChangeKindChanged,
			Field:                     tracedelta.ChangeFieldDuration,
			SpanName:                  "synthetic.operation",
			ServiceName:               "synthetic-service",
			Occurrence:                2,
			Before:                    "10ms",
			After:                     "20ms",
			BeforePresent:             true,
			AfterPresent:              true,
			DurationThresholdRelative: 0.20,
			DurationThresholdAbsolute: 5 * time.Millisecond,
		}},
		ChangedSpans: 1,
	}
	if !comparison.HasDifferences() {
		t.Fatal("Comparison.HasDifferences() = false, want true")
	}

	for name, write := range map[string]func(*bytes.Buffer) error{
		"text": func(output *bytes.Buffer) error {
			return tracedelta.WriteText(output, comparison, "baseline.json", "candidate.json")
		},
		"json": func(output *bytes.Buffer) error {
			return tracedelta.WriteJSON(output, comparison, "baseline.json", "candidate.json")
		},
		"html": func(output *bytes.Buffer) error {
			return tracedelta.WriteHTML(output, comparison, "baseline.json", "candidate.json")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			if err := write(&output); err != nil {
				t.Fatalf("write report: %v", err)
			}
			if !strings.Contains(output.String(), "synthetic.operation") {
				t.Fatalf("report does not contain public comparison data: %q", output.String())
			}
		})
	}
}

func TestV1PublicConstants(t *testing.T) {
	kinds := []tracedelta.ChangeKind{
		tracedelta.ChangeKindAdded,
		tracedelta.ChangeKindRemoved,
		tracedelta.ChangeKindChanged,
	}
	fields := []tracedelta.ChangeField{
		tracedelta.ChangeFieldNone,
		tracedelta.ChangeFieldStatus,
		tracedelta.ChangeFieldErrorType,
		tracedelta.ChangeFieldDuration,
	}
	if len(kinds) != 3 || len(fields) != 4 {
		t.Fatal("public constants are incomplete")
	}

	options := tracedelta.DefaultOptions()
	options.Normalization = tracedelta.NormalizationOptions{}
	options.Limits = tracedelta.Limits{
		MaxInputBytes:  tracedelta.DefaultMaxInputBytes,
		MaxSpans:       tracedelta.DefaultMaxSpans,
		MaxParentDepth: tracedelta.DefaultMaxParentDepth,
	}
	if options.Limits.MaxInputBytes != tracedelta.DefaultMaxInputBytes ||
		options.Limits.MaxSpans != tracedelta.DefaultMaxSpans ||
		options.Limits.MaxParentDepth != tracedelta.DefaultMaxParentDepth {
		t.Fatalf("DefaultOptions().Limits = %#v", options.Limits)
	}

	input := `{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"11111111111111111111111111111111","spanId":"1111111111111111","name":"operation","startTimeUnixNano":"1","endTimeUnixNano":"2"}]}]}]}`
	if _, err := tracedelta.Compare(strings.NewReader(input), strings.NewReader(input), options); err != nil {
		t.Fatalf("Compare() error = %v", err)
	}
	fixture := filepath.Join("..", "..", "testdata", "baseline.json")
	if _, err := tracedelta.CompareFiles(fixture, fixture, options); err != nil {
		t.Fatalf("CompareFiles() error = %v", err)
	}
}
