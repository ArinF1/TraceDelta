# TraceDelta

> Runtime behavior diffs for pull requests.

[![Project status: stable](https://img.shields.io/badge/status-stable-green.svg)](#project-status)
[![CI](https://github.com/ArinF1/TraceDelta/actions/workflows/ci.yml/badge.svg)](https://github.com/ArinF1/TraceDelta/actions/workflows/ci.yml)

> [TraceDelta v1.0.0](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0) is the stable release.

A source diff tells reviewers which lines changed. It does not tell them that checkout now writes an order before payment succeeds, calls inventory three times, drops a database predicate, or becomes materially slower. TraceDelta is being built to compare OpenTelemetry traces from a baseline and a candidate application version and report those runtime behavior changes directly.

## What it looks like

The included synthetic fixtures produce deterministic text like this:

```text
TraceDelta comparison

Baseline:  testdata/baseline.json
Candidate: testdata/candidate.json

Summary:
  Added spans:    1
  Removed spans:  1
  Changed spans:  2

Changes:
  ADDED    inventory.reserve
  REMOVED  cache.get
  CHANGED  checkout.handle status OK -> ERROR
  CHANGED  payment.charge duration 120ms -> 245ms (thresholds: >=20% and >=10ms)

Result: behavioral differences detected
```

The [MatterHarbor latency demo](examples/matterharbor/README.md) runs the same case-list request against a real ASP.NET Core API and PostgreSQL. In a local replay, the control passed at 6.72 ms. Adding a one-second delay took the HTTP span from 6.71 ms to 1,016.55 ms and produced exactly one finding. The manual workflow uploads HTML and JSON reports before enforcing the regression.

## Current capabilities

Version 1 supports a documented, strongly typed subset of OTLP JSON and retains the original synthetic fixtures as compatibility cases. It can:

- read baseline and candidate files sequentially into strongly typed models;
- parse one OTLP/HTTP JSON request or a trace-only OTLP File Exporter JSONL stream, including multiple records, resources, scopes, and traces;
- preserve recursive typed attributes and validate events and links while keeping unused payloads out of comparison evidence;
- accept numeric OTLP kind/status enums and exact 64-bit timestamp forms, ignore safe unknown fields, and reject malformed required fields or recognized non-trace envelopes contextually;
- replace generated IDs, absolute timestamps, and input-array order with a deterministic trace-preserving representation that retains root, internal-parent, and missing-external-parent relationships;
- floor durations through an explicit typed embedding option (disabled by default) and canonically project selected HTTP/RPC attributes without mutating parsed input;
- remove built-in credential/personal-data attributes plus caller-denied keys recursively before normalization or evidence construction;
- pair traces and spans deterministically using normalized root identity, safe semantic attributes, matched-parent context, and distinguishable sibling order while failing explicitly on unresolved ambiguity;
- report added and removed spans, status changes, safe `error.type` changes between error spans, and duration increases meeting relative and absolute thresholds;
- enforce per-input defaults of 32 MiB, 10,000 spans, 64 nested attribute-value levels, and 1,024 parent links, while rejecting zero-span captures;
- expose public-owned Go comparison/change types, constants, typed limit overrides, and short-write-safe report writers;
- render deterministic terminal, schema-versioned JSON, and self-contained offline HTML reports;
- identify development and release binaries through `version`/`--version`; and
- return exit code `0` for no meaningful differences, `1` for detected differences, and `2` for usage, file, capture, limit, parse, or output errors.

The supported input profile, compatibility extensions, and current exclusions are documented in [`testdata/README.md`](testdata/README.md); the machine report contract is in [`docs/json-report-schema.md`](docs/json-report-schema.md). This is a bounded trace-only profile, not universal OTLP or arbitrary vendor-exporter compatibility.

## v1.0 compatibility

Version 1.0 stabilizes the already useful v0.1 workflow. Its release points are:

- freeze the existing input, finding, CLI, Action, JSON, and public Go semantics for 1.x;
- fail closed on empty, oversized, over-count, or over-deep captures;
- make every report write and release artifact verifiably complete and identifiable;
- validate the exact release checkout with essential, race, fuzz, CLI, Action, and cross-platform packaging gates; and
- publish and independently verify `v1.0.0` only after those candidate checks pass.

The release boundary and verification gates are recorded in [ADR 0003](docs/decisions/0003-v1-stability-boundary.md) and the [roadmap](ROADMAP.md).

## Quick start

TraceDelta requires Go 1.26, the newest stable Go toolchain used by this repository at initialization.

```bash
go test ./...
go run ./cmd/tracedelta version
go run ./cmd/tracedelta compare \
  --baseline testdata/baseline.json \
  --candidate testdata/candidate.json
```

The example intentionally contains behavioral differences, so the comparison exits with code `1`. `go run` may display `exit status 1`; that is expected. Build the binary when a script needs to inspect the exact program exit code:

```bash
go build -o ./bin/tracedelta ./cmd/tracedelta
./bin/tracedelta compare --baseline testdata/baseline.json --candidate testdata/candidate.json
```

The comparison command, flags, output contract, and exit codes are specified in [`docs/cli-spec.md`](docs/cli-spec.md).

## Using TraceDelta with Coding Agents (MCP)

Build TraceDelta from this checkout and launch its local stdio server:

```bash
go build -o ./bin/tracedelta ./cmd/tracedelta
./bin/tracedelta mcp
```

On Windows, build with `go build -o .\bin\tracedelta.exe ./cmd/tracedelta` and use the full path to `tracedelta.exe` in your client. The MCP client starts the process for you, so you can stop any manually launched server before configuring the client. Replace `/absolute/path/to/tracedelta` in the examples with your binary's path.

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

Ask the agent to call `compare_traces` with absolute `baseline_path` and `candidate_path` values. Use `inspect_regression` with a returned `regression_id` for span-level evidence, and `check_gate` for the same pass/fail policy as CI. Use synthetic or sanitized captures with static span names. The client receives selected evidence and may include it in model context. [Tool inputs, limits, and redaction](docs/cli-spec.md#tracedelta-mcp)

## Versioned binaries

The release provides Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 binaries. Download the binary for your platform, `tracedelta_1.0.0_licenses.txt`, and `tracedelta_1.0.0_checksums.txt` from the [v1.0.0 release](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0). Verify the downloaded files before execution.

```bash
sha256sum --check tracedelta_1.0.0_checksums.txt --ignore-missing
```

See the release process for the exact artifact names, version output, and dry-run instructions. [Release process](docs/release-process.md)

## Development

For provider-neutral CI, use [`scripts/ci-compare.sh`](scripts/ci-compare.sh) to create JSON and HTML artifacts while preserving the distinction between regression exit `1` and tool/input exit `2`. The [copyable generic CI example](examples/ci/README.md) includes safe artifact-upload and troubleshooting guidance.

The reusable composite [GitHub Action](docs/github-action.md) builds the source selected by its pinned Action ref and exposes finite threshold/redaction inputs plus structured outcome/report outputs. Its [least-privilege pull-request example](examples/github-action/compare.yml) preserves reports before enforcing regressions and uses no secret or write permission.

The deterministic [example application](examples/regression-app/README.md) is exercised by public draft [PR #7](https://github.com/ArinF1/TraceDelta/pull/7): normal repository checks pass, the behavior comparison fails intentionally with the four documented findings, and all three reports are retained as one short-lived workflow artifact.

The [RAG example](examples/rag/README.md) shows how a trace comparison detects skipped retrieval when the candidate still prints the same answer.

For embedding TraceDelta in Go, the [public API tour](examples/api-tour/README.md) runs a tiny loopback fixture server and demonstrates `DefaultOptions`, reader and file comparison, typed findings, and all three report writers in one inspectable standard-library example.

Common commands are exposed through the Makefile:

```bash
make help
make check
make test-race
make run-example
```

`make check` formats/verifies the project as documented in [`docs/development.md`](docs/development.md). The equivalent shell entry point is `./scripts/check.sh`.

On Windows PowerShell 5.1, use the native bounded entry point. It runs formatting verification, tests, vet, and the CLI build serially, prevents overlapping repository checks, and applies a per-command timeout while retaining the normal shared Go cache:

```powershell
.\scripts\check.ps1
```

## Architecture

TraceDelta uses a staged local pipeline:

```text
OTLP JSON -> parse -> redact -> normalize -> match -> diff -> report
```

TraceDelta runs these stages locally for deterministic span comparison. [Architecture](docs/architecture.md) · [Initial architecture decision](docs/decisions/0001-initial-architecture.md) · [v1 compatibility](docs/decisions/0003-v1-stability-boundary.md)

## Project status

TraceDelta v1.0.0 was published on 2026-12-09. The 1.x compatibility and support policies are in effect. [Release](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0) · [Security policy](SECURITY.md)

The canonical Go module path is `github.com/ArinF1/TraceDelta`. Security reports should be sent privately to `tracedelta.security@gmail.com` as described in the [security policy](SECURITY.md).

- [Roadmap](ROADMAP.md)
- [Product specification](docs/product-spec.md)
- [Current state](docs/current-state.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## License

TraceDelta is available under the [MIT License](LICENSE).
