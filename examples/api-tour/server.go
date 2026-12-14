package main

import (
	"fmt"
	"net/http"

	"github.com/ArinF1/TraceDelta/examples/internal/checkout"
)

const baselineStartNano = uint64(1_700_000_000_000_000_000)

type snapshotVersion string

const (
	baselineVersion  snapshotVersion = "baseline"
	candidateVersion snapshotVersion = "candidate"
)

func snapshotHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /baseline.json", serveSnapshot(baselineVersion))
	mux.HandleFunc("GET /candidate.json", serveSnapshot(candidateVersion))
	return mux
}

func serveSnapshot(version snapshotVersion) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		contents, err := renderSnapshot(version)
		if err != nil {
			http.Error(w, "could not render synthetic snapshot", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(contents)
	}
}

func renderSnapshot(version snapshotVersion) ([]byte, error) {
	trace := checkout.Trace{
		Service: "api-tour", Scope: "tracedelta.api-tour", Version: "1.0.0",
		Email: string(version) + "@example.invalid", Start: baselineStartNano,
	}
	switch version {
	case baselineVersion:
		const root = "1111111111111111"
		trace.ID = "11111111111111111111111111111111"
		trace.Spans = []checkout.Span{
			{Name: "checkout.handle", SpanID: root, Route: "/checkout", Duration: 120_000_000, Kind: 2, StatusCode: 1, Note: "baseline root note"},
			{Name: "payment.charge", SpanID: "2222222222222222", ParentID: root, StartAfter: 10_000_000, Duration: 40_000_000, Kind: 3, StatusCode: 1, Note: "baseline payment note"},
			{Name: "cache.get", SpanID: "3333333333333333", ParentID: root, StartAfter: 55_000_000, Duration: 10_000_000, Kind: 3, StatusCode: 1, Note: "baseline cache note"},
			{Name: "validation.check", SpanID: "4444444444444444", ParentID: root, StartAfter: 70_000_000, Duration: 5_000_000, Kind: 1, StatusCode: 2, ErrorType: "example.ValidationError", Note: "baseline validation note"},
		}
	case candidateVersion:
		const root = "aaaaaaaaaaaaaaaa"
		trace.ID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		trace.Start += 900_000_000_000
		trace.Spans = []checkout.Span{
			{Name: "checkout.handle", SpanID: root, Route: "/checkout", Duration: 120_000_000, Kind: 2, StatusCode: 2, Note: "candidate root note"},
			{Name: "payment.charge", SpanID: "bbbbbbbbbbbbbbbb", ParentID: root, StartAfter: 10_000_000, Duration: 70_000_000, Kind: 3, StatusCode: 1, Note: "candidate payment note"},
			{Name: "inventory.reserve", SpanID: "cccccccccccccccc", ParentID: root, StartAfter: 55_000_000, Duration: 10_000_000, Kind: 3, StatusCode: 1, Note: "candidate inventory note"},
			{Name: "validation.check", SpanID: "dddddddddddddddd", ParentID: root, StartAfter: 85_000_000, Duration: 5_000_000, Kind: 1, StatusCode: 2, ErrorType: "example.PolicyError", Note: "candidate validation note"},
		}
	default:
		return nil, fmt.Errorf("unsupported snapshot version %q", version)
	}
	return checkout.Encode(trace)
}
