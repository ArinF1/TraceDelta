# Changelog

All notable changes to TraceDelta will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases follow [Semantic Versioning](https://semver.org/) within the documented compatibility policy.

## [Unreleased]

## [1.0.0] - 2026-12-09

### Added

- Local stdio MCP tools for trace comparison, redacted regression inspection, and the existing CI gate.
- A finite v1.0 stability contract that keeps the proven v0.1 input, finding, CLI, Action, and `tracedelta.report/v1` semantics while explicitly deferring new analyzers and distribution formats.
- Public-owned Go comparison/change types and constants, typed input safety limits, external-consumer contract coverage, and `version`/`--version` binary identity.
- Default per-input limits of 32 MiB, 10,000 aggregate spans, and 1,024 parent links, retaining the existing 64-level nested-attribute bound.
- Synthetic parser and deep-parent matching benchmarks plus exact/over-limit tests.
- A local MatterHarbor replay using fictional case data that exercises OpenTelemetry capture and reports a measured HTTP latency regression.

### Changed

- Empty baseline or candidate captures now fail instead of returning a passing no-difference result.
- Baseline and candidate now complete parse, redaction, and normalization sequentially; parent-aware span matching uses a retained ready frontier rather than repeated full-span scans.
- Text, JSON, and HTML writers now reject short writes, and text output escapes caller-constructed finding values.
- Release binaries embed the full requested version label; all five artifacts are inspected for it; release labels reject non-SemVer spellings; and the release workflow requires an exact annotated tag, runs essential, race, fuzz, generic-CLI, and Action-entry checks, rejects validation-created worktree changes, rechecks the remote tag, and marks prerelease tags before publication.
- The release workflow resolves the latest Go 1.26 patch before validation and packaging.
- Release bundles include a checksum-verified file with TraceDelta, Go, and third-party license notices.

### Security

- Updated the indirect `golang.org/x/sys` dependency to v0.44.0 for the Windows fix. [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024)

### Compatibility

- The existing OTLP profile, comparison defaults, finding semantics/order, CLI exit meanings, Action contract, and `tracedelta.report/v1` field meanings remain the v1 candidate boundary. Human text/HTML presentation, diagnostic prose, and JSON whitespace are not byte-stable APIs.

## [0.1.0] - 2026-07-21

### Added

- Initial repository structure, project memory, architecture documentation, and open-source governance files.
- A small local `tracedelta compare` vertical slice for simplified OTLP-compatible JSON fixtures.
- Deterministic text reporting for added spans, removed spans, status changes, and duration changes meeting relative and absolute thresholds.
- Synthetic baseline and candidate trace fixtures and unit tests for the current behavior.
- A representative canonical OTLP JSON fixture covering resource/scope context, numeric enums, exact 64-bit values, and primitive typed attributes.
- Paired synthetic normalization fixtures covering regenerated IDs, shifted clocks, reordered input, parent relationships, and explicit duration buckets.
- Local verification commands and GitHub Actions continuous integration configuration.
- A bounded Windows PowerShell validation entry point with serial Go checks, overlap prevention, process-tree cleanup, focused watchdog tests, and Windows CI coverage.
- A finite v0.1 release contract and delivery sequence covering realistic OTLP JSON, deterministic comparison, privacy-safe reports, reusable Action/example packaging, versioned binaries, and a 45–60 second demonstration.
- Deterministic one-to-one trace matching with safe evidence, structural disambiguation for repeated operations, explicit ambiguity errors, and trace-local span handoff.
- Parent-aware one-to-one span matching with safe semantic identity, deterministic sibling ordering, unique relationship-change fallback, no candidate reuse, and explicit non-sensitive duplicate ambiguity.
- A trace-only OTLP File Exporter JSONL fixture and parser support for multiple records, recursive `AnyValue` data, validated events/links, deterministic record merging, and actionable non-trace-envelope rejection.
- Early deterministic attribute redaction with conservative credential/personal-data defaults, recursive nested-key removal, caller-supplied case-insensitive deny keys, safe-key precedence, and derived service-name clearing.
- Typed safe `error.type` findings for matched error spans, with explicit missing/empty evidence, preserved status-transition behavior, terminal escaping, and no status-message or exception-content evidence.
- Configurable combined latency thresholds with `20%`/`10ms` defaults, explicit zero/short-span behavior, CLI duration parsing, and effective policy evidence in every duration finding.
- Deterministic `tracedelta.report/v1` JSON output with input metadata, summary, ordered findings/evidence, explicit result policy, standard-library escaping, a public writer, CLI format support, and golden/schema tests.
- Responsive standalone HTML output with contextual escaping, inline CSS, no scripts/external assets, shared finding order/policy, public and CLI support, structural tests, and desktop/responsive visual review.
- A finite CLI surface with repeatable additional redaction keys, buffered output-file creation, fail-closed overwrite behavior, explicit `--force`, input-target protection, and tests across all report formats and failure paths.
- A provider-neutral CI wrapper and reusable source-pinned composite GitHub Action with finite threshold/redaction inputs, structured `0`/`1`/`2` outputs, safe JSON/HTML artifact handling, fork-safe least-privilege workflow guidance, and real-binary smoke coverage.
- A deterministic synthetic OTLP example application and public deliberately regressed PR whose trusted-base Action workflow demonstrates added, removed, error, and latency findings while retaining terminal, JSON, and HTML reports.
- Focused parser-input, matcher-order, and reporter-escaping fuzz targets; bounded fuzz automation; and end-to-end CLI/composite-Action pass, regression, tool-error, and report-consistency gates.
- A least-privilege tag release workflow and fail-closed local builder for versioned Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 binaries with verified SHA-256 checksums and a non-publishing dry-run path.
- A published 52-second WebM demonstration, on-screen transcript, reproducible comparison/recording commands, and the public deliberately failing Action in PR #7.

### Changed

- Replaced pre-publication repository, Go module, and code-owner placeholders with the canonical GitHub metadata.
- Replaced the placeholder security contact with the monitored TraceDelta security mailbox.
- Published the source repository with successful CI, security reporting, dependency/security monitoring, and an active default-branch ruleset.
- Expanded parsing to a documented OTLP JSON subset with unknown-field tolerance, nonzero ID validation, canonical numeric enums, exact integer decoding, and type-preserving primitive attributes while retaining the original fixtures.
- Replaced input-order flattening with deterministic trace-preserving normalization that resolves parent relationships before dropping raw IDs, ranks relative start order, canonicalizes selected typed HTTP/RPC attributes, and supports an explicit typed duration bucket without changing the default CLI result.
- Deferred database-shape, general service/relationship, exhaustive exporter-compatibility, hosted, collection, and source-attribution work beyond v0.1 so the first release has a finite gate.

### Limitations

- Universal OTLP/vendor-exporter coverage, CLI normalization buckets, configuration files, arbitrary evidence/rule policy, and pull-request comment/check APIs are not implemented.
- v0.1.0 does not provide signing, package-manager publication, an SBOM, or a container image.

[Unreleased]: https://github.com/ArinF1/TraceDelta/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/ArinF1/TraceDelta/compare/v0.1.0...v1.0.0
[0.1.0]: https://github.com/ArinF1/TraceDelta/releases/tag/v0.1.0
