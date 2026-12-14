# Command-line specification

This document defines the implemented CLI and its v1 compatibility boundary. ADR 0003 governs intentional 1.x changes.

## Command overview

```text
tracedelta compare
tracedelta mcp
tracedelta version
tracedelta --version
```

## `tracedelta version`

Print the binary identity and exit `0`:

```text
tracedelta v1.0.0
```

`tracedelta --version` is equivalent. Ordinary development builds report `tracedelta dev`; release builds embed the full requested version label. The command accepts no arguments.

## `tracedelta compare`

Compare one baseline trace file with one candidate trace file.

```text
tracedelta compare \
  --baseline PATH \
  --candidate PATH \
  [--duration-threshold PERCENT] \
  [--duration-threshold-absolute DURATION] \
  [--redact-attribute KEY ...] \
  [--format text|json|html] \
  [--output PATH [--force]]
```

Example:

```bash
go run ./cmd/tracedelta compare \
  --baseline testdata/baseline.json \
  --candidate testdata/candidate.json
```

The example fixtures contain differences, so this invocation is expected to exit nonzero.

### Current flags

| Flag | Required | Default | Current behavior |
| --- | --- | --- | --- |
| `--baseline PATH` | Yes | none | Reads one reference OTLP/HTTP JSON object or trace-only OTLP File Exporter JSONL stream. |
| `--candidate PATH` | Yes | none | Reads one proposed OTLP/HTTP JSON object or trace-only OTLP File Exporter JSONL stream. |
| `--duration-threshold PERCENT` | No | `20%` | Minimum relative candidate duration increase. |
| `--duration-threshold-absolute DURATION` | No | `10ms` | Minimum absolute candidate duration increase. |
| `--redact-attribute KEY` | No, repeatable | none | Adds an exact case-insensitive key to built-in redaction. |
| `--format FORMAT` | No | `text` | Supports `text`, schema-versioned `json`, and standalone `html`. |
| `--output PATH` | No | empty | Writes the complete report to a newly created file instead of standard output. |
| `--force` | No | false | Allows replacing an existing `--output`; invalid without `--output`. |

No configuration-file, arbitrary rule, plugin, evidence-allowlist, or resource-limit flag is accepted in v1.

Each input may contain one OTLP/HTTP JSON object or a trace-only OTLP File Exporter JSON Lines stream. The accepted resource/scope/span fields, recursive attribute forms, event/link validation, compatibility extensions, and explicit exclusions are documented in [`testdata/README.md`](../testdata/README.md).

### Input safety envelope

The CLI applies the same finite defaults to baseline and candidate independently:

- at most 32 MiB of encoded input;
- at most 10,000 aggregate spans across all JSONL records;
- at most 64 nested OTLP `AnyValue` levels; and
- at most 1,024 parent links in one trace.

The parser reads no more than the configured byte maximum plus one detection byte. A parsed input containing no spans is an error rather than a passing comparison. Limit, empty-capture, and invalid-parent failures use exit `2` and do not produce a successful report.

Go callers can adjust byte, span, and parent-depth limits through typed options. The CLI deliberately keeps the stable defaults instead of adding tuning flags; inputs outside this test-trace envelope should be reduced or compared through the Go API with an explicit resource decision.

### Duration threshold

The relative threshold is a percentage with a trailing `%`, such as `20%` or `12.5%`. The absolute threshold is a non-negative Go duration such as `10ms`, `250us`, or `1s`; unitless nonzero values are invalid. Both thresholds must be met or exceeded, and only candidate increases are findings. Negative, non-finite, malformed, or overflowing values are usage errors.

The defaults are `20%` and `10ms`. A zero baseline satisfies the relative side for any positive candidate, but must still meet the absolute threshold. Setting either threshold to zero disables only that side; setting both to zero reports every positive increase. Decreases and equal durations never produce latency findings. Each duration finding includes the effective thresholds.

The normalization stage also has a distinct typed duration bucket for Go embedding callers. It floors each duration to a non-negative `time.Duration` width before matching; zero disables bucketing and is the current default. The CLI does not yet expose this option, and `--duration-threshold` remains solely the relative finding threshold rather than a normalization setting.

### Output and ordering

Without `--output`, successful comparison output is written to standard output. With `--output`, TraceDelta renders the complete report in memory before creating the destination with owner-only requested permissions. An existing path fails closed and remains unchanged unless `--force` is present. Output may never refer to either input path, including an existing filesystem alias. Parent directories are not created automatically. A comparison or rendering failure creates no new output file; file errors use exit `2`. A successfully written regression report still uses exit `1`.

Usage, read, parse, render, and output diagnostics are written to standard error. The text report contains:

1. a heading and the two input paths;
2. summary counts;
3. an ordered change list; and
4. a result statement.

Changes are ordered deterministically by change category and then stable span key; multiple changes for one span use a stable rule order. Determinism is a 1.x compatibility requirement even though precise text and HTML presentation may evolve.

Current error findings preserve status transitions as `status BEFORE -> AFTER`. When both matched spans have `ERROR` status, a changed string `error.type` produces a separate `error.type BEFORE -> AFTER` finding. Missing and present-empty evidence render as `(missing)` and `(empty)`. Status messages, exception messages, and stack traces are never finding evidence.

`--format json` writes one `tracedelta.report/v1` object with input path metadata, summary counts, the shared ordered findings/evidence, and a `no_differences`/`differences` result whose embedded exit code matches the process. Tool/input errors produce exit `2` and no successful report object. The exact fields and compatibility policy are documented in [`json-report-schema.md`](json-report-schema.md).

`--format html` writes one complete UTF-8 HTML document with inline CSS, no scripts, and no external resources. It contains the same inputs, summary counts, ordered findings, evidence, and result outcome as text/JSON. Dynamic values are control-normalized and escaped with Go's contextual HTML templating. The layout is responsive and works offline; use `--output report.html` to save it without sending report content to the terminal.

### Additional redacted keys

Each `--redact-attribute KEY` adds one organization-specific exact key to the conservative built-in rules. The flag can be repeated; surrounding whitespace is removed and comparison is case-insensitive. Empty keys are usage errors. Additional rules always win over the fixed safe evidence set, so `--redact-attribute http.route`, `--redact-attribute error.type`, or `--redact-attribute service.name` removes that evidence before matching/diffing. The option narrows evidence only; no CLI option can add a new evidence key. See [`privacy-and-security.md`](privacy-and-security.md) for built-in coverage and residual risk.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Comparison completed and found no meaningful differences. |
| `1` | Comparison completed and found behavioral differences under the current policy. |
| `2` | Invalid command/flags, unsupported format, unreadable/empty/over-limit input, or parse/validation/output failure. |

Behavioral differences are a successful comparison result, not a parse error. Scripts must treat `1` separately from `2`.

When invoked through `go run`, the Go tool may print `exit status 1` and itself return a wrapper-specific nonzero code. CI should build/use the TraceDelta binary when it needs the exact documented process code.

Configuration files and arbitrary rule/plugin configuration are outside v1. Typed Go options remain explicit values passed through orchestration rather than globals.

## `tracedelta mcp`

Launch the local MCP server with `tracedelta mcp`. It accepts no positional arguments or settings flags. Stdout is reserved for newline-delimited JSON-RPC frames. Process diagnostics and `tracedelta mcp --help` go to stderr. Tool input errors leave the session available for the next call. The process exits `0` on a clean disconnect and `2` for a usage or server failure.

### Client setup

Use a trusted client. It can ask the server to open local files accessible to your account. Use sanitized captures with static span names because the client may include operation labels and other evidence in model context.

The client starts the server. Replace `/absolute/path/to/tracedelta` with the full path to your binary. On Windows, use the path to `tracedelta.exe` and escape backslashes in JSON.

**Codex**

```bash
codex mcp add tracedelta -- /absolute/path/to/tracedelta mcp
```

[Codex MCP configuration](https://developers.openai.com/codex/mcp)

**Claude Code**

```bash
claude mcp add --transport stdio tracedelta -- /absolute/path/to/tracedelta mcp
```

[Claude Code MCP configuration](https://code.claude.com/docs/en/mcp)

**Cursor** uses a project-level `.cursor/mcp.json` file:

```json
{
  "mcpServers": {
    "tracedelta": {
      "command": "/absolute/path/to/tracedelta",
      "args": ["mcp"]
    }
  }
}
```

[Cursor MCP configuration](https://cursor.com/docs/mcp)

### Tool inputs

Start with `compare_traces` and the absolute paths to both captures. Pass a returned `regression_id` to `inspect_regression` for details, or call `check_gate` for the CI verdict.

All tools accept the following fields.

| Field | Type | Meaning |
| --- | --- | --- |
| `baseline_path` | Required string | Readable local baseline OTLP JSON or JSONL file. |
| `candidate_path` | Required string | Readable local candidate OTLP JSON or JSONL file. |
| `duration_threshold_percent` | Optional number | Minimum non-negative relative increase. `20` means 20% and is the default. |
| `duration_threshold_absolute` | Optional string | Minimum non-negative increase expressed as a Go duration, for example `10ms` (default) or `0s`. |
| `redaction_config_path` | Optional string | Local JSON file of up to 64 KiB containing `{"redact_attribute_keys":["http.route"]}`. Extra keys extend built-in redaction. |

Absolute paths avoid differences in client working directories. Both trace files must meet the same input limits as `compare`. Input frames are capped at 64 KiB. Built-in redaction always runs before normalized evidence is created.

| Tool | Result |
| --- | --- |
| `compare_traces` | `pass` or `fail`, complete counts, and up to 10 each of new errors, resolved errors, and latency regressions. Error lists include added and removed spans with `ERROR` status. Latency is ranked by descending absolute increase in nanoseconds, with ties in comparison order. |
| `inspect_regression` | Supply exactly one of `regression_id` or an exact `operation` name that identifies a single changed span. Returns the available sides, status, latency delta, match signals, selected redacted attributes, and findings. When the baseline duration is zero the percentage delta is omitted. |
| `check_gate` | An explicit `passed` verdict, a total count, and the first 10 blocking findings in comparison order. Every CLI finding blocks the gate, including resolved errors and added or removed spans. The verdict is a normal result even on failure. |

Use the same paths and options when passing a regression ID from `compare_traces` or `check_gate` to `inspect_regression`. IDs are scoped to one comparison. Displayed operation labels are capped at 128 characters. Use the ID when a label is shortened or a name matches multiple spans.

The detailed output can show a standard HTTP method and masks other selected attribute values. It indicates the presence and change of `error.type` while masking its value. Service names, raw IDs, clocks, status messages, and parser excerpts are omitted. [Privacy and security](privacy-and-security.md)

## 1.x compatibility policy

The `compare` flag names/defaults, overwrite guarantees, `version` identity paths, and exit meanings are stable for 1.x. New default findings or evidence keys require a new major version unless introduced through an explicit opt-in, because they can change a previously passing CI result.

Human-readable text, diagnostic wording, JSON whitespace, and HTML markup/CSS may evolve without a major version. Finding semantics and deterministic order, output escaping, the JSON field contract, and result/exit policy remain stable. Automation should consume `tracedelta.report/v1`, not scrape text or HTML.

## Generic CI invocation

Use the repository's provider-neutral [`scripts/ci-compare.sh`](../scripts/ci-compare.sh) wrapper when a CI job needs both JSON and HTML artifacts without writing report content to its log. It accepts four positional arguments—a built TraceDelta binary, a baseline file, a candidate file, and a new report-directory path—followed only by value pairs for `--duration-threshold`, `--duration-threshold-absolute`, or repeatable `--redact-attribute`. It performs the same comparison once per selected format and verifies that both runs agree.

The wrapper preserves `tracedelta-report.json` and `tracedelta-report.html` for completed comparisons, returning `0` for no findings and `1` for findings. It returns `2` for missing files, invalid inputs, tool/output failure, absent reports, or inconsistent results and removes any partial reports. The report directory must not already exist. A complete copyable CI gate and artifact-upload guidance are in [`examples/ci/README.md`](../examples/ci/README.md).
