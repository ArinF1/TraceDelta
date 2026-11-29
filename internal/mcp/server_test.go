package mcp

import (
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSDKRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	serverSession, err := newServer("test", io.Discard).Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = serverSession.Close() }()
	client := sdk.NewClient(&sdk.Implementation{Name: "tracedelta-test", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint ||
			tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
			t.Fatalf("invalid tool metadata: %+v", tool)
		}
		type schema struct {
			Type       string `json:"type"`
			Required   []string
			Properties map[string]struct {
				Type        any
				Description string
			}
		}
		in := decodeJSON[schema](t, tool.InputSchema)
		out := decodeJSON[schema](t, tool.OutputSchema)
		if in.Type != "object" || out.Type != "object" || len(out.Properties) == 0 {
			t.Fatalf("object schemas missing for %s", tool.Name)
		}
		for _, field := range []string{"baseline_path", "candidate_path"} {
			if !slices.Contains(in.Required, field) || in.Properties[field].Type != "string" || in.Properties[field].Description == "" {
				t.Fatalf("%s schema lacks required documented string %s", tool.Name, field)
			}
		}
		for _, field := range []string{"duration_threshold_percent", "duration_threshold_absolute", "redaction_config_path"} {
			if slices.Contains(in.Required, field) || in.Properties[field].Description == "" {
				t.Fatalf("%s schema lacks optional documented property %s", tool.Name, field)
			}
		}
		if tool.Name == "inspect_regression" && (in.Properties["operation"].Type != "string" || in.Properties["regression_id"].Type != "string") {
			t.Fatalf("inspection selectors missing: %+v", in)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"check_gate", "compare_traces", "inspect_regression"}) {
		t.Fatalf("tools/list returned %v", names)
	}

	call := func(name string, arguments any) *sdk.CallToolResult {
		t.Helper()
		result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: arguments})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return result
	}
	assertStable := func(name string, arguments any) any {
		t.Helper()
		first := call(name, arguments)
		if first.IsError || first.StructuredContent == nil || len(first.Content) != 1 {
			t.Fatalf("%s returned %s", name, marshal(t, first))
		}
		text, ok := first.Content[0].(*sdk.TextContent)
		if !ok || marshal(t, decodeJSON[any](t, json.RawMessage(text.Text))) != marshal(t, decodeJSON[any](t, first.StructuredContent)) {
			t.Fatalf("%s fallback does not match structured content", name)
		}
		want := marshal(t, first)
		for range 4 {
			if got := marshal(t, call(name, arguments)); got != want {
				t.Fatalf("%s returned unstable bytes\nfirst: %s\nnext:  %s", name, want, got)
			}
		}
		return first.StructuredContent
	}

	input := fixtureInput()
	summary := decodeJSON[compareOutput](t, assertStable("compare_traces", input))
	if summary.Status != "fail" || len(summary.LatencyRegressions) != 1 {
		t.Fatalf("unexpected comparison: %+v", summary)
	}
	inspection := decodeJSON[inspectOutput](t, assertStable("inspect_regression", inspectInput{
		comparisonInput: input, RegressionID: summary.LatencyRegressions[0].ID,
	}))
	if inspection.Operation != "payment.charge" || inspection.DeltaNS == nil || *inspection.DeltaNS != 125_000_000 {
		t.Fatalf("unexpected inspection: %+v", inspection)
	}
	gate := decodeJSON[gateOutput](t, assertStable("check_gate", input))
	if gate.Passed || gate.ViolationCount != summary.Counts.Findings {
		t.Fatalf("unexpected gate: %+v", gate)
	}

	invalid := call("compare_traces", map[string]any{"candidate_path": input.CandidatePath})
	if !invalid.IsError || !strings.Contains(marshal(t, invalid), "baseline_path") {
		t.Fatalf("invalid schema argument returned %s", marshal(t, invalid))
	}
	badSelector := call("inspect_regression", inspectInput{comparisonInput: input, Operation: "unknown"})
	if !badSelector.IsError || !strings.Contains(marshal(t, badSelector), "no changed span") {
		t.Fatalf("bad selector returned %s", marshal(t, badSelector))
	}
	privateInput := comparisonInput{
		BaselinePath:  writeTestFile(t, "baseline.json", privateTrace("SYNTHETIC_PRIVATE_BEFORE", 1)),
		CandidatePath: writeTestFile(t, "candidate.json", privateTrace("SYNTHETIC_PRIVATE_AFTER", 2)),
	}
	privateDetail := call("inspect_regression", inspectInput{comparisonInput: privateInput, Operation: "synthetic.work"})
	if body := marshal(t, privateDetail); privateDetail.IsError || strings.Contains(body, "SYNTHETIC_PRIVATE") || !strings.Contains(body, masked) {
		t.Fatalf("unexpected wire evidence: %s", body)
	}
	if result := call("check_gate", input); result.IsError {
		t.Fatalf("server stopped handling requests after a tool error: %s", marshal(t, result))
	}
}

func decodeJSON[T any](t *testing.T, value any) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(marshal(t, value)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
