# Changelog

## [Unreleased]

- Added an [offline RAG example](examples/rag/README.md) that detects skipped retrieval even when the answer stays the same.
- Removed the one-time branch exception from the example regression workflow. Changes to the shared checkout fixture now trigger comparison too.
- Retired `scripts/update-project-state.sh` and the v0.1 recording tools. The [video and recording sources](examples/regression-app/README.md#video) remain available.

## [1.0.0] - 2026-12-09

### Added

- `tracedelta mcp` provides read-only tools to compare traces, inspect a regression, and check the CI result. See [client setup](docs/cli-spec.md#client-setup).
- The [Go package](pkg/tracedelta/) defines its own public comparison types, constants, and input limits.
- `tracedelta version` and `tracedelta --version` identify release binaries and development builds.
- The [MatterHarbor example](examples/matterharbor/README.md) demonstrates an HTTP latency regression using PostgreSQL and fictional case data.

### Changed

- **Empty captures now fail with exit code `2`.** Each input defaults to 32 MiB, 10,000 spans, 64 levels of nested attribute values, and 1,024 parent links. Go callers can adjust the byte, span, and parent limits.
- TraceDelta prepares one capture at a time to reduce peak memory use. Matching deep traces no longer requires a full scan for each parent level.
- Report writers return an error on short writes. Text reports escape control characters in caller-supplied values.
- Release builds verify the annotated tag, run checks against the tagged commit, and check the version in all five binaries. The SHA-256 manifest now covers the bundled license notices.

### Security

- Updated `golang.org/x/sys` to v0.44.0 for [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024) on Windows.

### Compatibility

The [1.x compatibility policy](docs/release-process.md#versioning) covers the input profile, comparison rules and ordering, CLI, GitHub Action, public Go API, and `tracedelta.report/v1`. Scripts should read JSON because text and HTML presentation can change.

## [0.1.0] - 2026-07-21

- Introduced local comparisons for OTLP/HTTP JSON and trace-only File Exporter JSONL, with deterministic matching and attribute redaction.
- Added findings for added and removed spans, status and `error.type` changes, and slowdowns meeting both the relative and absolute thresholds.
- Added text, JSON, and offline HTML reports, a GitHub Action, a shell wrapper for other CI providers, and a [pull request demonstration](examples/regression-app/README.md#video).
- Published Linux, macOS, and Windows binaries with SHA-256 checksums.

[Unreleased]: https://github.com/ArinF1/TraceDelta/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0
[0.1.0]: https://github.com/ArinF1/TraceDelta/releases/tag/v0.1.0
