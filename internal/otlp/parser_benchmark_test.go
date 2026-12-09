package otlp

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func BenchmarkParseSyntheticSpans(b *testing.B) {
	for _, spanCount := range []int{1_000, 10_000} {
		input := syntheticSpanDocument(spanCount)
		b.Run(fmt.Sprintf("spans-%d", spanCount), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(input)))
			for range b.N {
				snapshot, err := Parse(bytes.NewReader(input))
				if err != nil {
					b.Fatalf("Parse() error = %v", err)
				}
				if len(snapshot.Traces) != 1 || len(snapshot.Traces[0].Spans) != spanCount {
					b.Fatalf("Parse() spans = %#v, want one trace with %d spans", snapshot.Traces, spanCount)
				}
			}
		})
	}
}

func syntheticSpanDocument(spanCount int) []byte {
	var document strings.Builder
	document.Grow(spanCount * 180)
	document.WriteString(`{"resourceSpans":[{"scopeSpans":[{"spans":[`)
	for index := range spanCount {
		if index > 0 {
			document.WriteByte(',')
		}
		fmt.Fprintf(
			&document,
			`{"traceId":"11111111111111111111111111111111","spanId":"%016x","name":"operation","kind":1,"startTimeUnixNano":"%d","endTimeUnixNano":"%d"}`,
			index+1,
			index,
			index+1,
		)
	}
	document.WriteString(`]}]}]}`)
	return []byte(document.String())
}
