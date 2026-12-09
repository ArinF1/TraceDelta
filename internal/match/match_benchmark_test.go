package match

import (
	"fmt"
	"testing"

	"github.com/ArinF1/TraceDelta/internal/model"
)

func BenchmarkPairSpansReadyFrontier(b *testing.B) {
	for _, shape := range []string{"chain", "wide"} {
		spanCounts := []int{64, 256, 1_024}
		if shape == "wide" {
			spanCounts = append(spanCounts, 10_000)
		}
		for _, spanCount := range spanCounts {
			b.Run(fmt.Sprintf("%s-%d", shape, spanCount), func(b *testing.B) {
				baseline := syntheticNormalizedSpans(shape, spanCount)
				candidate := append([]model.NormalizedSpan(nil), baseline...)
				b.ReportAllocs()
				for range b.N {
					result := Result{}
					if err := pairSpans(baseline, candidate, &result); err != nil {
						b.Fatalf("pairSpans() error = %v", err)
					}
					if len(result.Paired) != spanCount {
						b.Fatalf("pairSpans() paired %d spans, want %d", len(result.Paired), spanCount)
					}
				}
			})
		}
	}
}

func syntheticNormalizedSpans(shape string, spanCount int) []model.NormalizedSpan {
	spans := make([]model.NormalizedSpan, spanCount)
	for index := range spans {
		parent := model.ParentReference{Kind: model.ParentRoot}
		if index > 0 {
			parent.Kind = model.ParentSpan
			if shape == "chain" {
				parent.SpanIndex = index - 1
			}
		}
		spans[index] = model.NormalizedSpan{
			Key:        model.SpanKey{Name: "operation", Kind: "SPAN_KIND_INTERNAL"},
			Parent:     parent,
			StartOrder: index,
		}
	}
	return spans
}
