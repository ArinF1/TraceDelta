# Backlog

## Proposed work

### TD-041 — Evaluate retrieval quality in the RAG example

Use fictional questions with known relevant documents and measure recall at a fixed rank cutoff. Demonstrate a ranking regression even when the retrieval span is present. Keep the query, passages, and generated text out of traces. Builds on [TD-040](../examples/rag/README.md).

### TD-009 — Compare database operation shapes safely

Test changes to the database system, operation, table or collection, and predicate structure. Exclude literal and bound values from evidence. Reject unsupported forms or report an explicit limitation, and update the [privacy guide](privacy-and-security.md).

### TD-017 — Explain ambiguous matches

Report competing signals without trace values. Test configurable handling, deterministic results under reordering, and distinct CLI and JSON diagnostics for ambiguity and parse failures. Preserve the [matching rules](trace-matching.md) by default.

### TD-019 — Measure resource use beyond the default limits

When a workload calls for higher limits, profile synthetic captures beyond the current byte, span, and parent-depth bounds. Identify matching bottlenecks and document memory, CPU, and safe failure behavior before proposing a change.

### TD-020 — Investigate source attribution

Document which telemetry metadata can support source links, how to handle uncertainty, and what data might be exposed. Keep prototypes opt-in and verify any claims with representative tests.

## Completed

See the [changelog](../CHANGELOG.md) for user-visible changes and the [session log](session-log.md) for historical validation.

| Work | Tasks |
| --- | --- |
| Simplified span pairing, shared the checkout encoder, and retired obsolete demo and CI tooling | TD-043 |
| [v1.0 documentation cleanup](../README.md), release references, and verified examples | TD-042 |
| [RAG retrieval example](../examples/rag/README.md) | TD-040 |
| [Local MCP tools](decisions/0004-local-mcp.md) and [MatterHarbor replay](../examples/matterharbor/README.md) | TD-039, TD-038 |
| [1.x compatibility](decisions/0003-v1-stability-boundary.md) and [v1.0.0 publication](current-state.md) | TD-036, TD-037 |
| [Go API tour](../examples/api-tour/README.md) and [recorded demo](demo.md) | TD-035, TD-034 |
| [v0.1 scope](decisions/0002-v0.1-release-boundary.md), regression PR, release checks, and binaries | TD-030, TD-031, TD-032, TD-033 |
| Repository metadata, security contact, publication, and Windows validation | TD-026, TD-027, TD-028, TD-029 |
| [Input formats](../testdata/README.md) and [redaction](privacy-and-security.md) | TD-004, TD-018, TD-016 |
| Normalization, [matching](trace-matching.md), error and latency rules | TD-005, TD-006, TD-007, TD-008, TD-010 |
| JSON, HTML, and CLI output policy | TD-011, TD-012, TD-013 |
| [Generic CI](../examples/ci/README.md) and [GitHub Action](github-action.md) | TD-014, TD-015 |
| Repository setup, initial comparator, and CI | TD-001, TD-002, TD-003 |

## Deferred

These proposals need separate review before implementation.

- **TD-021** Hosted trace storage requires an operating model, threat model, and architecture decision.
- **TD-022** A dashboard needs a use case that offline reports cannot cover.
- **TD-023** Running applications or collecting traces requires a separate security review for untrusted code.
- **TD-024** Probabilistic findings require a design decision and validation plan before affecting CI.
- **TD-025** Metrics and logs need separate requirements and data models.
