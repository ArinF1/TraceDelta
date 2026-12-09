# TraceDelta roadmap

This roadmap defines a finite v1.0 stability release, not an expanding feature wishlist. The prioritized task details live in [`docs/tasks.md`](docs/tasks.md). [ADR 0003](docs/decisions/0003-v1-stability-boundary.md) fixes the v1 compatibility boundary; [ADR 0002](docs/decisions/0002-v0.1-release-boundary.md) remains the historical first-release decision.

## v1.0 release points

Version 1.0 stabilizes the proven v0.1 product slice. It does not need another analyzer, UI, service, plugin system, or report schema to justify the major version.

### 1. Freeze one useful compatibility contract

- Keep the documented OTLP/HTTP JSON and trace-only File Exporter JSONL profile.
- Keep deterministic matching, early redaction, current finding categories, `20%`/`10ms` defaults, CLI flags, Action inputs/outputs, exit codes `0`/`1`/`2`, and `tracedelta.report/v1`.
- Replace internal Go result aliases with public-owned documented types and constants.
- Require new 1.x finding rules or evidence keys to be opt-in so a minor release cannot silently turn an existing pass into exit `1`.

Exit gate: an external Go consumer test covers every promised public symbol, existing v0.1 fixtures remain compatible, and the accepted ADR distinguishes stable semantics from changeable presentation.

### 2. Fail closed on missing or unreasonable capture data

- Reject baseline or candidate inputs that contain no spans.
- Default each input to 32 MiB, 10,000 aggregate spans, 64 nested attribute-value levels, and 1,024 parent links per trace.
- Let Go callers deliberately adjust byte, span, and parent-depth limits; keep the CLI on safe defaults.
- Process baseline and candidate sequentially, bound parser reads, and avoid rescanning every span at each parent depth.

Exit gate: exact-boundary and limit-plus-one tests return contextual value-free errors, malformed/empty/oversized captures cannot create a passing report, and synthetic benchmarks characterize representative and adversarial shapes.

### 3. Make artifacts supportable and publication fail closed

- Add `tracedelta version` and `tracedelta --version`; development builds identify themselves honestly.
- Embed the requested tag in every release binary, inspect all five artifacts for it, and execute the native binary in the release smoke.
- Include license notices in the release bundle and verify their checksum alongside the binaries.
- Detect report short writes rather than returning success with a truncated artifact.
- Require an annotated tag, run essential, race, fuzz, generic-CLI, and Action-entry gates on its exact checkout, reject a validation-modified tree, and recheck the remote tag target before publication.

Exit gate: the candidate release bundle verifies its checksums and native version, all required gates pass from the candidate source, and tag publication cannot run after a failed gate.

### 4. Publish v1.0.0

- Finalize the v1 changelog and support policy from the reviewed candidate.
- Create an annotated `v1.0.0` tag only after TD-036 is complete.
- Independently download, checksum, and version-check every published binary.
- Update supported-version and current-state documentation only when publication is real.

Exit gate: a clean machine can identify and verify the published binary, reproduce the documented comparison, and consume the stable CLI, JSON, Action, or Go contract.

## Already established by v0.1

The finite v0.1 sequence below is complete. TraceDelta v0.1.0 is published with the documented OTLP profile, deterministic matching and bounded findings, redaction, three report formats, reusable Action, synthetic regression PR, verification matrix, five checksum-verified binaries, and a 52-second demonstration.

## Completed v0.1 release sequence

### 1. Trustworthy input and correspondence

- Accept one OTLP/HTTP JSON request object or a trace-only OTLP File Exporter JSONL stream, including multiple resource/scope groups and traces, nested attribute values, events, and links.
- Match corresponding traces and spans deterministically using normalized structure and safe semantic evidence.
- Surface unresolved ambiguity instead of using raw generated IDs or arbitrary input order.

Exit gate: reordered equivalent inputs compare identically; repeated operations are one-to-one; unsupported envelopes fail with actionable diagnostics.

### 2. Bounded regression rules and privacy

- Detect added and removed spans.
- Detect error-state changes using span status and the safe `error.type` attribute, never error messages or stack traces.
- Detect candidate latency regressions only when configurable relative and absolute thresholds are both met; default to `20%` and `10ms`.
- Redact built-in credential/personal-data keys and caller-supplied denylisted keys before matching evidence or findings are created.

Exit gate: each rule has finding, non-finding, boundary, and deterministic-order tests; redacted values cannot reach terminal, JSON, HTML, or diagnostics covered by the comparison result.

### 3. Consistent reports and CLI policy

- Render terminal, schema-versioned JSON, and standalone offline HTML from one result.
- Provide bounded flags/configuration for latency thresholds, additional redacted keys, output destination, and safe overwrite behavior.
- Preserve exit codes `0` (pass), `1` (regression), and `2` (invocation/input/tool failure).

Exit gate: all formats contain the same ordered findings and policy outcome; JSON encoding and HTML escaping have contract tests.

### 4. Reusable pull-request workflow

- Package a least-privilege reusable GitHub Action for caller-supplied baseline and candidate artifacts.
- Add a synthetic example application and a deliberately regressed public pull request that exercises every v0.1 finding category.
- Add end-to-end integration coverage and the useful race/fuzz gates around the completed workflow.

Exit gate: the example pull request distinguishes regression exit `1` from tool failure `2`, exposes no secret or production trace data, and preserves reports as reviewable artifacts.

### 5. Publish v0.1

- Publish tagged binaries for Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 with SHA-256 checksums.
- Pin the reusable Action through the release tag and document installation/upgrade behavior.
- Publish a reproducible 45–60 second demonstration linked from the README.
- Complete the release checklist and update version/support documentation.

Exit gate: a clean machine can download and verify a binary, reproduce the example comparison, and follow the one-minute demonstration using the published v0.1 tag.

## Explicitly outside the v1.0 gate

The following do not block v1.0:

- database statement-shape comparison;
- general service-call and parent/relationship change rules;
- exhaustive OTLP/vendor/file-export compatibility;
- hosted storage, dashboards, collectors, or automatic application execution;
- metrics or log comparison;
- pull-request comment/check APIs beyond normal Action summary/artifact behavior;
- source attribution, statistical aggregation across repeated runs, or AI-generated findings;
- a plugin/rule runtime; and
- broad performance engineering beyond the documented safety envelope.

Post-v1 priorities will be selected from observed user needs rather than added to the stability gate in advance.
