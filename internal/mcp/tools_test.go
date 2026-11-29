package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ArinF1/TraceDelta/internal/diff"
)

func fixtureInput() comparisonInput {
	return comparisonInput{
		BaselinePath:  filepath.Join("..", "..", "testdata", "baseline.json"),
		CandidatePath: filepath.Join("..", "..", "testdata", "candidate.json"),
	}
}

func TestCompareTraces(t *testing.T) {
	input := fixtureInput()
	_, out, err := compareTraces(t.Context(), nil, input)
	if err != nil {
		t.Fatal(err)
	}
	wantCounts := counts{MatchedSpans: 3, AddedSpans: 1, RemovedSpans: 1, ChangedSpans: 2, Findings: 4, NewErrors: 1, LatencyRegressions: 1}
	if out.Status != "fail" || out.Counts != wantCounts || len(out.NewErrors) != 1 ||
		out.NewErrors[0].Operation != "checkout.handle" || len(out.LatencyRegressions) != 1 {
		t.Fatalf("unexpected fixture comparison: %+v", out)
	}
	latency := out.LatencyRegressions[0]
	if latency.Operation != "payment.charge" || latency.ID == "" || latency.DeltaNS != 125_000_000 ||
		latency.BaselineNS != 120_000_000 || latency.CandidateNS != 245_000_000 {
		t.Fatalf("unexpected latency: %+v", latency)
	}
	input.BaselinePath, input.CandidatePath = input.CandidatePath, input.BaselinePath
	_, out, err = compareTraces(t.Context(), nil, input)
	if err != nil || out.Counts.ResolvedErrors != 1 || len(out.ResolvedErrors) != 1 ||
		out.ResolvedErrors[0].Operation != "checkout.handle" || out.Counts.LatencyRegressions != 0 {
		t.Fatalf("reverse comparison = %+v, %v", out, err)
	}
}

func TestInspectRegression(t *testing.T) {
	input := fixtureInput()
	_, summary, err := compareTraces(t.Context(), nil, input)
	if err != nil {
		t.Fatal(err)
	}
	_, out, err := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, RegressionID: summary.LatencyRegressions[0].ID})
	if err != nil || out.Operation != "payment.charge" || out.MatchStatus != "matched" ||
		out.Baseline == nil || out.Candidate == nil || len(out.MatchSignals) == 0 ||
		out.DeltaNS == nil || *out.DeltaNS != 125_000_000 || out.Percent == nil ||
		len(out.Findings) != 1 || out.Findings[0].Field != diff.FieldDuration {
		t.Fatalf("latency inspection = %+v, %v", out, err)
	}
	for _, tt := range []struct {
		operation, status, errorChange string
		baseline, candidate            bool
	}{
		{"checkout.handle", "matched", "new", true, true},
		{"inventory.reserve", "added", "none", false, true},
		{"cache.get", "removed", "none", true, false},
	} {
		t.Run(tt.operation, func(t *testing.T) {
			_, got, err := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, Operation: tt.operation})
			if err != nil || got.MatchStatus != tt.status || got.ErrorChange != tt.errorChange ||
				(got.Baseline != nil) != tt.baseline || (got.Candidate != nil) != tt.candidate {
				t.Fatalf("inspection = %+v, %v", got, err)
			}
		})
	}
}

func TestCheckGate(t *testing.T) {
	input := fixtureInput()
	_, out, err := checkGate(t.Context(), nil, input)
	if err != nil || out.Passed || out.ViolationCount != 4 || len(out.Violations) != 4 ||
		out.Violations[0].Kind != diff.KindAdded || out.Violations[3].Field != diff.FieldDuration {
		t.Fatalf("failing gate = %+v, %v", out, err)
	}
	input.DurationPercent = new(200.0)
	_, out, err = checkGate(t.Context(), nil, input)
	if err != nil || out.ViolationCount != 3 {
		t.Fatalf("gate with relative override = %+v, %v", out, err)
	}
	input.DurationPercent, input.DurationAbsolute = new(0.0), "126ms"
	_, out, err = checkGate(t.Context(), nil, input)
	if err != nil || out.ViolationCount != 3 {
		t.Fatalf("gate with absolute override = %+v, %v", out, err)
	}
	input.CandidatePath = input.BaselinePath
	_, out, err = checkGate(t.Context(), nil, input)
	if err != nil || !out.Passed || out.ViolationCount != 0 || len(out.Violations) != 0 {
		t.Fatalf("passing gate = %+v, %v", out, err)
	}
}

func TestToolsRejectBadInputs(t *testing.T) {
	malformed := writeTestFile(t, "malformed.json", `{"resourceSpans":`)
	empty := writeTestFile(t, "empty.json", `{"resourceSpans":[]}`)
	invalidConfig := writeTestFile(t, "invalid-config.json", `{"redact_attribute_keys":[],"disable_defaults":true}`)
	for _, tt := range []struct {
		name   string
		update func(*comparisonInput)
		want   string
	}{
		{"missing", func(in *comparisonInput) { in.BaselinePath = filepath.Join(t.TempDir(), "absent") }, "baseline_path file was not found"},
		{"directory", func(in *comparisonInput) { in.CandidatePath = t.TempDir() }, "candidate_path must refer to a regular file"},
		{"empty path", func(in *comparisonInput) { in.BaselinePath = "" }, "baseline_path must be a non-empty"},
		{"malformed", func(in *comparisonInput) { in.CandidatePath = malformed }, "candidate_path must contain a valid"},
		{"empty capture", func(in *comparisonInput) { in.CandidatePath = empty }, "candidate_path must contain a valid"},
		{"negative", func(in *comparisonInput) { in.DurationPercent = new(-1.0) }, "duration_threshold_percent"},
		{"invalid duration", func(in *comparisonInput) { in.DurationAbsolute = "tomorrow" }, "duration_threshold_absolute"},
		{"invalid config", func(in *comparisonInput) { in.RedactionConfigPath = invalidConfig }, "redaction_config_path must contain"},
		{"missing config", func(in *comparisonInput) { in.RedactionConfigPath = filepath.Join(t.TempDir(), "absent") }, "redaction_config_path file was not found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := fixtureInput()
			tt.update(&input)
			_, _, compareErr := compareTraces(t.Context(), nil, input)
			_, _, inspectErr := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, Operation: "payment.charge"})
			_, _, gateErr := checkGate(t.Context(), nil, input)
			for _, err := range []error{compareErr, inspectErr, gateErr} {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("tool error = %v, want %q", err, tt.want)
				}
			}
		})
	}
	for _, tt := range []struct{ id, operation, want string }{
		{"", "", "exactly one"},
		{"r1", "cache.get", "exactly one"},
		{"r999", "", "no changed span"},
		{"", "unknown", "no changed span"},
		{"", "auth.validate", "no changed span"},
	} {
		_, _, err := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: fixtureInput(), RegressionID: tt.id, Operation: tt.operation})
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("inspect selector %q/%q returned %v, want %q", tt.id, tt.operation, err, tt.want)
		}
	}
}

func TestToolsRedactBeforeReturningEvidence(t *testing.T) {
	typeBefore, typeAfter := "SYNTHETIC_PRIVATE_TYPE_BEFORE", "SYNTHETIC_PRIVATE_TYPE_AFTER"
	input := comparisonInput{
		BaselinePath:  writeTestFile(t, "baseline.json", privateTrace(typeBefore, 100_000_000)),
		CandidatePath: writeTestFile(t, "candidate.json", privateTrace(typeAfter, 250_000_000)),
	}
	for _, extraKeys := range []string{"", `{"redact_attribute_keys":["HTTP.REQUEST.METHOD","error.type"]}`} {
		if extraKeys != "" {
			input.RedactionConfigPath = writeTestFile(t, "redaction.json", extraKeys)
		}
		_, summary, err := compareTraces(t.Context(), nil, input)
		if err != nil || len(summary.LatencyRegressions) != 1 {
			t.Fatalf("compare = %+v, %v", summary, err)
		}
		_, inspection, err := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, RegressionID: summary.LatencyRegressions[0].ID})
		if err != nil {
			t.Fatal(err)
		}
		_, gate, err := checkGate(t.Context(), nil, input)
		if err != nil {
			t.Fatal(err)
		}
		for _, output := range []any{summary, inspection, gate} {
			body := marshal(t, output)
			for _, forbidden := range []string{"SYNTHETIC_PRIVATE", "authorization", "user.email", "service.name", "stacktrace"} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("unsafe output (%q): %s", forbidden, body)
				}
			}
		}
		if inspection.Baseline.Attributes["http.route"] != masked || inspection.Candidate.Attributes["rpc.method"] != masked {
			t.Fatalf("free-form attributes were not masked: %+v", inspection)
		}
		if extraKeys == "" {
			if inspection.Baseline.Attributes["http.request.method"] != "GET" || inspection.ErrorChange != "changed_type" ||
				!inspection.Candidate.ErrorTypePresent || len(inspection.Findings) != 2 ||
				inspection.Findings[0].After == nil || *inspection.Findings[0].After != masked {
				t.Fatalf("unexpected default projection: %s", marshal(t, inspection))
			}
		} else if _, exists := inspection.Baseline.Attributes["http.request.method"]; exists ||
			inspection.ErrorChange != "none" || inspection.Candidate.ErrorTypePresent || len(inspection.Findings) != 1 {
			t.Fatalf("additional denylist was ignored: %s", marshal(t, inspection))
		}
	}
	input.CandidatePath = writeTestFile(t, "bad-attribute.json", strings.Replace(privateTrace(typeAfter, 1),
		`"stringValue":"SYNTHETIC_PRIVATE_ROUTE"`, `"intValue":"SYNTHETIC_PRIVATE_MALFORMED_VALUE"`, 1))
	_, _, err := compareTraces(t.Context(), nil, input)
	if err == nil || !strings.Contains(err.Error(), "candidate_path") || strings.Contains(err.Error(), "SYNTHETIC_PRIVATE") {
		t.Fatalf("unsafe malformed-trace error: %v", err)
	}
}

func TestSummaryOrderingAndBounds(t *testing.T) {
	input := comparisonInput{
		BaselinePath:  writeTestFile(t, "baseline.json", wideTrace(false)),
		CandidatePath: writeTestFile(t, "candidate.json", wideTrace(true)),
	}
	_, out, err := compareTraces(t.Context(), nil, input)
	if err != nil || len(out.LatencyRegressions) != 10 || out.Counts.LatencyRegressions != 12 ||
		out.LatencyRegressions[0].Operation != "op11" || out.LatencyRegressions[1].Operation != "op10" ||
		out.LatencyRegressions[2].Operation != "op00" {
		t.Fatalf("bounded latency ordering = %+v, %v", out, err)
	}
	_, gate, err := checkGate(t.Context(), nil, input)
	if err != nil || len(gate.Violations) != 10 || gate.ViolationCount != 12 {
		t.Fatalf("bounded gate = %+v, %v", gate, err)
	}
	input.BaselinePath = writeTestFile(t, "repeat-baseline.json", strings.ReplaceAll(wideTrace(false), "op01", "op00"))
	input.CandidatePath = writeTestFile(t, "repeat-candidate.json", strings.ReplaceAll(wideTrace(true), "op01", "op00"))
	_, _, err = inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, Operation: "op00"})
	if err == nil || !strings.Contains(err.Error(), "multiple changed spans") {
		t.Fatalf("ambiguous operation selector error = %v", err)
	}
}

func TestRegressionIDsDistinguishSpanKinds(t *testing.T) {
	const otherKind = `"name":"op00","kind":2`
	input := comparisonInput{
		BaselinePath:  writeTestFile(t, "baseline.json", strings.Replace(wideTrace(false), `"name":"op01"`, otherKind, 1)),
		CandidatePath: writeTestFile(t, "candidate.json", strings.Replace(wideTrace(true), `"name":"op01"`, otherKind, 1)),
	}
	_, summary, err := compareTraces(t.Context(), nil, input)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]string)
	for _, item := range summary.LatencyRegressions {
		if item.Operation == "op00" {
			ids[item.SpanKind] = item.ID
		}
	}
	if len(ids) != 2 || ids["SPAN_KIND_SERVER"] == "" || ids["SPAN_KIND_UNSPECIFIED"] == "" ||
		ids["SPAN_KIND_SERVER"] == ids["SPAN_KIND_UNSPECIFIED"] {
		t.Fatalf("IDs by span kind = %v", ids)
	}
	for kind, id := range ids {
		_, out, err := inspectRegression(t.Context(), nil, inspectInput{comparisonInput: input, RegressionID: id})
		if err != nil || out.SpanKind != kind || out.MatchStatus != "matched" {
			t.Fatalf("inspection for %s = %+v, %v", kind, out, err)
		}
	}
}

func wideTrace(changed bool) string {
	spans := []string{`{"traceId":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","spanId":"1111111111111111","name":"root","startTimeUnixNano":"0","endTimeUnixNano":"1000000000"}`}
	for i := range 12 {
		start := i * 10_000_000
		duration := 50_000_000
		if changed {
			duration += 50_000_000
			if i >= 10 {
				duration += i * 1_000_000
			}
		}
		spans = append(spans, fmt.Sprintf(`{"traceId":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","spanId":"%016x","parentSpanId":"1111111111111111","name":"op%02d","startTimeUnixNano":"%d","endTimeUnixNano":"%d"}`, i+1, i, start, start+duration))
	}
	return `{"resourceSpans":[{"scopeSpans":[{"spans":[` + strings.Join(spans, ",") + `]}]}]}`
}

func privateTrace(errorType string, endNS int) string {
	return fmt.Sprintf(`{"resourceSpans":[{"resource":{"attributes":[
		{"key":"service.name","value":{"stringValue":"SYNTHETIC_PRIVATE_SERVICE"}},
		{"key":"user.email","value":{"stringValue":"SYNTHETIC_PRIVATE_EMAIL"}}
	]},"scopeSpans":[{"spans":[{
		"traceId":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","spanId":"1111111111111111",
		"name":"synthetic.work","startTimeUnixNano":"0","endTimeUnixNano":"%d",
		"status":{"code":2,"message":"SYNTHETIC_PRIVATE_MESSAGE"},
		"attributes":[
			{"key":"http.request.header.authorization","value":{"stringValue":"SYNTHETIC_PRIVATE_TOKEN"}},
			{"key":"http.route","value":{"stringValue":"SYNTHETIC_PRIVATE_ROUTE"}},
			{"key":"http.request.method","value":{"stringValue":"GET"}},
			{"key":"rpc.method","value":{"stringValue":"SYNTHETIC_PRIVATE_METHOD"}},
			{"key":"exception.stacktrace","value":{"stringValue":"SYNTHETIC_PRIVATE_STACKTRACE"}},
			{"key":"error.type","value":{"stringValue":"%s"}}
		]
	}]}]}]}`, endNS, errorType)
}

func writeTestFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func marshal(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
