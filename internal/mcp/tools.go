package mcp

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ArinF1/TraceDelta/internal/diff"
	"github.com/ArinF1/TraceDelta/internal/model"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const resultLimit = 10

type regressionRef struct {
	ID        string `json:"regression_id" jsonschema:"Use this ID with the same trace files and options to inspect this span."`
	Operation string `json:"operation" jsonschema:"Span operation label, limited to 128 characters."`
	SpanKind  string `json:"span_kind"`
}

type counts struct {
	MatchedSpans       int `json:"matched_spans"`
	AddedSpans         int `json:"added_spans"`
	RemovedSpans       int `json:"removed_spans"`
	ChangedSpans       int `json:"changed_spans"`
	Findings           int `json:"findings"`
	NewErrors          int `json:"new_errors"`
	ResolvedErrors     int `json:"resolved_errors"`
	LatencyRegressions int `json:"latency_regressions"`
}

type latencyRegression struct {
	regressionRef
	BaselineNS  int64    `json:"baseline_ns"`
	CandidateNS int64    `json:"candidate_ns"`
	DeltaNS     int64    `json:"delta_ns"`
	Percent     *float64 `json:"delta_percent,omitempty" jsonschema:"Percentage change, omitted when the baseline is zero."`
}

type compareOutput struct {
	Status             string              `json:"status" jsonschema:"pass or fail under the CLI policy."`
	Counts             counts              `json:"counts" jsonschema:"Full comparison totals, including findings omitted from the bounded lists."`
	NewErrors          []regressionRef     `json:"new_errors" jsonschema:"Up to 10 spans entering ERROR, including added ERROR spans."`
	ResolvedErrors     []regressionRef     `json:"resolved_errors" jsonschema:"Up to 10 spans leaving ERROR, including removed ERROR spans."`
	LatencyRegressions []latencyRegression `json:"latency_regressions" jsonschema:"Up to 10 regressions ranked by decreasing absolute nanosecond increase, then comparison order."`
}

type finding struct {
	Kind   diff.Kind  `json:"kind"`
	Field  diff.Field `json:"field,omitempty"`
	Before *string    `json:"before,omitempty"`
	After  *string    `json:"after,omitempty"`
}

type inspectInput struct {
	comparisonInput
	RegressionID string `json:"regression_id,omitempty" jsonschema:"ID returned by compare_traces or check_gate. Provide exactly one of regression_id and operation."`
	Operation    string `json:"operation,omitempty" jsonschema:"Exact operation name with a single changed span. Provide exactly one of regression_id and operation."`
}

type spanDetail struct {
	DurationNS       int64             `json:"duration_ns"`
	Status           model.StatusCode  `json:"status"`
	ErrorTypePresent bool              `json:"error_type_present"`
	ParentKind       model.ParentKind  `json:"parent_kind"`
	StartOrder       int               `json:"start_order" jsonschema:"Normalized start rank within the trace."`
	Occurrence       int               `json:"occurrence" jsonschema:"Normalized occurrence within this input for the same service, operation, and span kind."`
	Attributes       map[string]string `json:"attributes" jsonschema:"Selected span attributes after redaction. Free-form values are masked."`
}

type inspectOutput struct {
	regressionRef
	MatchStatus  string      `json:"match_status" jsonschema:"matched, added, or removed."`
	MatchSignals []string    `json:"match_signals"`
	Baseline     *spanDetail `json:"baseline,omitempty"`
	Candidate    *spanDetail `json:"candidate,omitempty"`
	DeltaNS      *int64      `json:"delta_ns,omitempty"`
	Percent      *float64    `json:"delta_percent,omitempty"`
	ErrorChange  string      `json:"error_change" jsonschema:"new, resolved, changed_type, or none."`
	Findings     []finding   `json:"findings"`
}

type violation struct {
	regressionRef
	finding
}

type gateOutput struct {
	Passed         bool        `json:"passed"`
	ViolationCount int         `json:"violation_count"`
	Violations     []violation `json:"violations" jsonschema:"Up to 10 blocking findings in the comparison order."`
}

type spanKey struct {
	changeKind diff.Kind
	key        model.SpanKey
	occurrence int
}

type regression struct {
	ref       regressionRef
	key       spanKey
	baseline  *model.NormalizedSpan
	candidate *model.NormalizedSpan
	signals   []string
	findings  []finding
}

type analysis struct {
	regressions []regression
	totals      counts
	violations  []violation
}

// analyze joins the core findings to the exact normalized spans that produced
// them. The first finding for each span assigns its comparison-local ID.
func analyze(ctx context.Context, input comparisonInput) (analysis, error) {
	compared, err := compareFiles(ctx, input)
	if err != nil {
		return analysis{}, err
	}
	result, matches := compared.Diff, compared.Matches
	out := analysis{
		totals: counts{
			MatchedSpans: len(matches.Paired), AddedSpans: result.AddedSpans, RemovedSpans: result.RemovedSpans,
			ChangedSpans: result.ChangedSpans, Findings: len(result.Changes),
		},
		violations: []violation{},
	}
	indexes := make(map[spanKey]int)
	for i, change := range result.Changes {
		key := spanKey{change.Kind, model.SpanKey{
			ServiceName: change.ServiceName, Name: change.SpanName, Kind: compared.SpanKinds[i],
		}, change.Occurrence}
		index, exists := indexes[key]
		if !exists {
			index = len(out.regressions)
			indexes[key] = index
			out.regressions = append(out.regressions, regression{
				key: key,
				ref: regressionRef{fmt.Sprintf("r%d", index+1), operationLabel(change.SpanName), key.key.Kind},
			})
		}
		item := &out.regressions[index]
		finding := safeFinding(change)
		item.findings = append(item.findings, finding)
		if len(out.violations) < resultLimit {
			out.violations = append(out.violations, violation{item.ref, finding})
		}
	}
	for i := range matches.Paired {
		pair := &matches.Paired[i]
		if index, ok := indexes[spanKey{diff.KindChanged, pair.Baseline.Key, pair.Baseline.Occurrence}]; ok {
			item := &out.regressions[index]
			item.baseline, item.candidate = &pair.Baseline, &pair.Candidate
			item.signals = pair.Evidence.Signals
		}
	}
	for i := range matches.Added {
		span := &matches.Added[i]
		out.regressions[indexes[spanKey{diff.KindAdded, span.Key, span.Occurrence}]].candidate = span
	}
	for i := range matches.Removed {
		span := &matches.Removed[i]
		out.regressions[indexes[spanKey{diff.KindRemoved, span.Key, span.Occurrence}]].baseline = span
	}
	return out, nil
}

func compareTraces(ctx context.Context, _ *sdk.CallToolRequest, input comparisonInput) (*sdk.CallToolResult, compareOutput, error) {
	comparison, err := analyze(ctx, input)
	if err != nil {
		return nil, compareOutput{}, err
	}
	out := compareOutput{
		Status: "pass", Counts: comparison.totals, NewErrors: []regressionRef{}, ResolvedErrors: []regressionRef{},
		LatencyRegressions: []latencyRegression{},
	}
	if out.Counts.Findings > 0 {
		out.Status = "fail"
	}
	for _, regression := range comparison.regressions {
		switch regression.errorChange() {
		case "new":
			out.Counts.NewErrors++
			if len(out.NewErrors) < resultLimit {
				out.NewErrors = append(out.NewErrors, regression.ref)
			}
		case "resolved":
			out.Counts.ResolvedErrors++
			if len(out.ResolvedErrors) < resultLimit {
				out.ResolvedErrors = append(out.ResolvedErrors, regression.ref)
			}
		}
		for _, finding := range regression.findings {
			if finding.Field == diff.FieldDuration {
				out.Counts.LatencyRegressions++
				out.LatencyRegressions = append(out.LatencyRegressions, regression.latency())
			}
		}
	}
	sort.SliceStable(out.LatencyRegressions, func(i, j int) bool {
		return out.LatencyRegressions[i].DeltaNS > out.LatencyRegressions[j].DeltaNS
	})
	out.LatencyRegressions = out.LatencyRegressions[:min(len(out.LatencyRegressions), resultLimit)]
	return nil, out, nil
}

func inspectRegression(ctx context.Context, _ *sdk.CallToolRequest, input inspectInput) (*sdk.CallToolResult, inspectOutput, error) {
	if (strings.TrimSpace(input.RegressionID) == "") == (strings.TrimSpace(input.Operation) == "") {
		return nil, inspectOutput{}, errors.New("provide exactly one of regression_id and operation")
	}
	comparison, err := analyze(ctx, input.comparisonInput)
	if err != nil {
		return nil, inspectOutput{}, err
	}
	var selected *regression
	for i := range comparison.regressions {
		item := &comparison.regressions[i]
		if item.ref.ID == input.RegressionID || item.key.key.Name == input.Operation {
			if selected != nil {
				return nil, inspectOutput{}, errors.New("operation identifies multiple changed spans; select a regression_id from compare_traces or check_gate")
			}
			selected = item
		}
	}
	if selected == nil {
		return nil, inspectOutput{}, errors.New("no changed span matches the selector; use a regression_id from the same comparison or an exact changed operation name")
	}
	out := inspectOutput{
		regressionRef: selected.ref, MatchSignals: []string{}, ErrorChange: selected.errorChange(),
		Baseline: projectSpan(selected.baseline), Candidate: projectSpan(selected.candidate), Findings: selected.findings,
	}
	switch selected.key.changeKind {
	case diff.KindAdded:
		out.MatchStatus = "added"
	case diff.KindRemoved:
		out.MatchStatus = "removed"
	case diff.KindChanged:
		out.MatchStatus = "matched"
		out.MatchSignals = append(out.MatchSignals, selected.signals...)
		latency := selected.latency()
		out.DeltaNS, out.Percent = &latency.DeltaNS, latency.Percent
	}
	return nil, out, nil
}

func checkGate(ctx context.Context, _ *sdk.CallToolRequest, input comparisonInput) (*sdk.CallToolResult, gateOutput, error) {
	comparison, err := analyze(ctx, input)
	if err != nil {
		return nil, gateOutput{}, err
	}
	return nil, gateOutput{
		Passed: comparison.totals.Findings == 0, ViolationCount: comparison.totals.Findings,
		Violations: comparison.violations,
	}, nil
}

func (item regression) latency() latencyRegression {
	before, after := item.baseline.Duration.Nanoseconds(), item.candidate.Duration.Nanoseconds()
	result := latencyRegression{regressionRef: item.ref, BaselineNS: before, CandidateNS: after, DeltaNS: after - before}
	if before != 0 {
		result.Percent = new(float64(result.DeltaNS) / float64(before) * 100)
	}
	return result
}

func (item regression) errorChange() string {
	before := item.baseline != nil && item.baseline.Status == model.StatusError
	after := item.candidate != nil && item.candidate.Status == model.StatusError
	switch {
	case !before && after:
		return "new"
	case before && !after:
		return "resolved"
	}
	for _, finding := range item.findings {
		if finding.Field == diff.FieldErrorType {
			return "changed_type"
		}
	}
	return "none"
}

const masked = "[redacted]"

func safeFinding(change diff.Change) finding {
	out := finding{Kind: change.Kind, Field: change.Field}
	switch change.Field {
	case diff.FieldStatus, diff.FieldDuration:
		out.Before, out.After = &change.Before, &change.After
	case diff.FieldErrorType:
		if change.BeforePresent {
			out.Before = new(masked)
		}
		if change.AfterPresent {
			out.After = new(masked)
		}
	}
	return out
}

func projectSpan(span *model.NormalizedSpan) *spanDetail {
	if span == nil {
		return nil
	}
	out := &spanDetail{
		DurationNS: span.Duration.Nanoseconds(), Status: span.Status, ErrorTypePresent: span.ErrorTypePresent,
		ParentKind: span.Parent.Kind, StartOrder: span.StartOrder, Occurrence: span.Occurrence,
		Attributes: make(map[string]string, len(span.Attributes)),
	}
	for _, attr := range span.Attributes {
		value := masked
		if attr.Key == "http.request.method" && attr.Type == model.AttributeValueString {
			switch attr.Value {
			case "CONNECT", "DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT", "QUERY", "TRACE":
				value = attr.Value
			}
		}
		out.Attributes[attr.Key] = value
	}
	return out
}

func operationLabel(name string) string {
	remaining := 127
	for index := range name {
		if remaining == 0 {
			return name[:index] + "…"
		}
		remaining--
	}
	return name
}
