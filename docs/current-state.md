# Project status

[**v1.0.0**](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0) is the stable release. The [release workflow](https://github.com/ArinF1/TraceDelta/actions/runs/48313650411) published the annotated tag at `c0e0047` on 2026-12-09. Independent downloads verified the five binary versions and all six SHA-256 entries, including the license notices. The binaries are unsigned.

See [supported versions](../SECURITY.md), the [changelog](../CHANGELOG.md), and the [1.x compatibility policy](decisions/0003-v1-stability-boundary.md).

## Since v1.0.0

- The [offline RAG example](../examples/rag/README.md) demonstrates a removed retrieval span when the answer stays the same.
- The [quick start](../README.md#try-it-locally) reproduces the four fixture findings. The [GitHub Action guide](github-action.md) and copyable workflow now reference v1.0.0.

The two checkout examples now [share an encoder](../examples/internal/checkout/trace.go). The [original video production files](demo.md#recording-source) remain available in the v1.0.0 source archive. CI uses the Make targets and runs the example comparison for all matching pull requests.

## Implementation and limits

The [CLI](cli-spec.md), [Go API](../pkg/tracedelta/), and [MCP tools](cli-spec.md#tracedelta-mcp) share the same local [comparison pipeline](architecture.md). The [Action](github-action.md) builds the CLI at the selected ref.

- Inputs must follow the [trace-only JSON or JSONL profile](../testdata/README.md). Each capture defaults to 32 MiB, 10,000 spans, 64 levels of nested attributes, and 1,024 parent links. Empty captures and unresolved matches are errors.
- Every [finding](product-spec.md#comparison-rules) counts toward the result, including a resolved error. There are no separate severity levels. Reparenting alone, event and link payloads, and SQL statement shapes have no dedicated rules.
- [Redaction](privacy-and-security.md) filters attributes. Span names remain visible, including in MCP results. Clients may send selected evidence to a model.
- The [MatterHarbor replay](../examples/matterharbor/README.md) was verified locally using v0.1.0. Hosted execution and artifact upload remain unverified.

See the [backlog](tasks.md) for open work.
