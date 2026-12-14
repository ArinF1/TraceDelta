// Package checkout encodes the synthetic OTLP trace used by the checkout examples.
package checkout

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Trace is a single checkout request from one service.
type Trace struct {
	ID, Service, Scope, Version string
	Email                       string
	Start                       uint64
	Spans                       []Span
}

// Span describes one operation with times relative to the checkout start, in nanoseconds.
type Span struct {
	Name       string
	SpanID     string
	ParentID   string
	StartAfter uint64
	Duration   uint64
	Kind       int
	StatusCode int
	ErrorType  string
	Note       string
	Route      string
}

type exportRequest struct {
	ResourceSpans []resourceSpans `json:"resourceSpans"`
}

type resourceSpans struct {
	Resource   resource     `json:"resource"`
	ScopeSpans []scopeSpans `json:"scopeSpans"`
}

type resource struct {
	Attributes []attribute `json:"attributes"`
}

type scopeSpans struct {
	Scope scope      `json:"scope"`
	Spans []wireSpan `json:"spans"`
}

type scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type wireSpan struct {
	TraceID           string      `json:"traceId"`
	SpanID            string      `json:"spanId"`
	ParentSpanID      string      `json:"parentSpanId,omitempty"`
	Name              string      `json:"name"`
	Kind              int         `json:"kind"`
	StartTimeUnixNano string      `json:"startTimeUnixNano"`
	EndTimeUnixNano   string      `json:"endTimeUnixNano"`
	Attributes        []attribute `json:"attributes,omitempty"`
	Status            status      `json:"status"`
}

type status struct {
	Code int `json:"code"`
}

type attribute struct {
	Key   string         `json:"key"`
	Value attributeValue `json:"value"`
}

type attributeValue struct {
	StringValue string `json:"stringValue"`
}

func attr(key, value string) attribute {
	return attribute{Key: key, Value: attributeValue{StringValue: value}}
}

// Encode renders a deterministic, indented OTLP/HTTP JSON request.
func Encode(trace Trace) ([]byte, error) {
	spans := make([]wireSpan, 0, len(trace.Spans))
	for _, spec := range trace.Spans {
		var attributes []attribute
		if spec.Note != "" {
			attributes = append(attributes, attr("example.internal.note", spec.Note))
		}
		if spec.Route != "" {
			attributes = append(attributes, attr("http.route", spec.Route))
		}
		if spec.ErrorType != "" {
			attributes = append(attributes, attr("error.type", spec.ErrorType))
		}
		spans = append(spans, wireSpan{
			TraceID:           trace.ID,
			SpanID:            spec.SpanID,
			ParentSpanID:      spec.ParentID,
			Name:              spec.Name,
			Kind:              spec.Kind,
			StartTimeUnixNano: fmt.Sprint(trace.Start + spec.StartAfter),
			EndTimeUnixNano:   fmt.Sprint(trace.Start + spec.StartAfter + spec.Duration),
			Attributes:        attributes,
			Status:            status{Code: spec.StatusCode},
		})
	}

	attrs := []attribute{attr("service.name", trace.Service)}
	if trace.Email != "" {
		attrs = append(attrs, attr("user.email", trace.Email))
	}
	request := exportRequest{ResourceSpans: []resourceSpans{{
		Resource: resource{Attributes: attrs},
		ScopeSpans: []scopeSpans{{
			Scope: scope{Name: trace.Scope, Version: trace.Version},
			Spans: spans,
		}},
	}}}

	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(request); err != nil {
		return nil, fmt.Errorf("encode OTLP JSON: %w", err)
	}
	return output.Bytes(), nil
}
