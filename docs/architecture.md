# Architecture

The CLI, public Go API, and local MCP server share one in-memory comparison pipeline. Callers supply two trace exports. The comparator runs locally without a collector, database, or network connection.

## Data flow

```mermaid
flowchart TD
    A["Baseline, then candidate"] --> B["Parse → Redact → Normalize"]
    B --> C["Match traces and spans"]
    C --> D["Apply comparison rules"]
    D --> E["Ordered findings"]
    E --> F["Go API"]
    F --> G["Text, JSON, HTML"]
    F --> H["CLI exit code"]
    E --> I["MCP tools"]
    C -->|Normalized matches| I
```

The [GitHub Action](github-action.md) builds the CLI from the selected ref. It uses the same reports and exit codes as a local run.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/tracedelta` | Parse commands and flags, manage standard streams, and select process exit codes. |
| `pkg/tracedelta` | Expose public Go types, options, limits, comparison functions, and writers. |
| `internal/compare` | Orchestrate the shared pipeline and return findings with their normalized matches. |
| `internal/mcp` | Register the [stdio tools](decisions/0004-local-mcp.md), restrict evidence, and separate tool errors from gate verdicts. |
| `internal/model` | Define the domain types shared across stages. |
| `internal/otlp` | Decode and validate the [supported trace formats](../testdata/README.md). |
| `internal/redact` | Remove denied attributes before they can influence evidence. |
| `internal/normalize` | Resolve parents and canonicalize order, timing, and identity fields. |
| `internal/match` | Pair traces and spans one-to-one or return an ambiguity error. |
| `internal/diff` | Apply the [comparison rules](product-spec.md#comparison-rules) and order findings. |
| `internal/report` | Render text, JSON, and HTML from a single comparison result. |

## Input preparation

TraceDelta finishes parsing, redacting, and normalizing the baseline before starting the candidate. This limits how much raw data it holds at once.

### Parsing

The parser reads at most one byte past the configured limit to detect oversize inputs. It counts spans across all JSONL records and rejects duplicates across records. The comparison layer rejects empty snapshots, even when the envelope itself is valid OTLP.

The parser keeps exact timestamps and typed recursive attributes. It validates events and links, then discards their payloads. See the [wire format](../testdata/README.md) for field requirements and the [CLI limits](cli-spec.md#input-safety-envelope) for default bounds.

### Redaction

The redactor copies the snapshot and removes denied keys from resource, scope, span, and nested attributes. Denying `service.name` also clears the derived service field. Applying these rules before normalization keeps denied values out of match keys and reports. The [privacy guide](privacy-and-security.md) describes the remaining exposure.

### Normalization

- Resolve parent links before dropping raw IDs. Each span is a root, has a local parent index, or references a parent missing from the export. Reject cycles and excessive depth before sorting subtrees.
- Replace absolute start times with ranks within each trace. Equal timestamps share a rank. Order traces and sibling subtrees by structure so input array order has no effect.
- Keep exact durations by default. Go callers can floor durations to a fixed bucket before the separate latency checks.
- Sort and retain typed scalar values for `http.request.method`, `http.route`, `rpc.method`, and `rpc.service`. Keep string `error.type` evidence separate from identity. Treat other types as missing.

## Matching and comparison

The matcher groups traces by their root operations. It pairs unique exact structures first, then accepts a partial overlap only when each side is the other's unique best match. Within each trace pair, it matches parents before children and only visits newly eligible children at each level.

The [matching rules](trace-matching.md) allow an otherwise unique operation to change parent. Each span can appear in at most one pair. Unresolved ties return an error with counts and signal categories, without trace values.

The diff stage applies the [comparison rules](product-spec.md#comparison-rules) to paired and unpaired spans. It records the effective thresholds for a slowdown and distinguishes missing, empty, and present error types. Reporters never recompute these decisions.

## Reports and errors

Text, [JSON](json-report-schema.md), and HTML use the same ordered findings. The JSON and HTML writers buffer the document before writing. HTML uses `html/template` for escaping, embeds its CSS, and loads no external resources. Public writers return `io.ErrShortWrite` if a write silently truncates the report.

A completed comparison returns a result even when there are differences. The CLI maps that result to exit `0` or `1`. Invalid commands, failed comparisons, and output errors produce diagnostics on stderr and exit `2`. Preserve the underlying error and input role when wrapping failures.

The MCP server reserves stdout for JSON-RPC. A failed gate returns a normal verdict. Recoverable tool errors leave the session open. The server restricts the evidence it returns, including when a client asks for details about a single span.

## Compatibility

The [1.x compatibility policy](decisions/0003-v1-stability-boundary.md) covers public interfaces and comparison semantics. Internal package types can change independently. See the [decision records](decisions/) for the rationale and the [development guide](development.md) for tests and benchmarks.
