# Prioritized tasks

This is the execution backlog and status record. Work on one task at a time, normally the first unblocked task in **Now**. Reprioritize explicitly; do not silently expand a task. A task moves to **Completed** only after its acceptance criteria are demonstrated.

## Now

No implementation task is selected.

## Next

Select one post-v1 task for implementation.

## After v1.0

These tasks remain useful but do not block the v1 stability release.

### TD-041 — Evaluate retrieval quality on the RAG example

- **Description:** Add a fixed set of fictional questions with known relevant documents and measure retrieval recall at a fixed rank cutoff.
- **Acceptance criteria:** A ranking regression lowers recall even when the retrieval span still exists. Evaluator fixtures are synthetic and traces omit the query, passages, and generated text.
- **Dependencies:** TD-040, separate prioritization.

### TD-009 — Compare database operation shapes safely

- **Description:** Detect meaningful database system/operation/statement-shape changes without reporting bound values or sensitive literals.
- **Acceptance criteria:** System, operation, table/collection, and predicate-shape cases are tested; literal-only changes do not produce leaked values; unsupported statement forms fail closed or emit an explicit limitation; privacy documentation matches behavior.
- **Relevant files:** `internal/diff/`, `internal/normalize/`, `internal/model/`, `docs/privacy-and-security.md`
- **Dependencies:** v1.0, separate prioritization

### TD-017 — Improve ambiguity diagnostics beyond the v1 minimum

- **Description:** Add configurable policy and richer diagnostics for uncertain trace/span matches without forcing misleading findings.
- **Acceptance criteria:** Diagnostics list non-sensitive competing signals; policy is configurable and tested; deterministic behavior holds across reordered input; CLI and JSON distinguish ambiguity from parse failure.
- **Relevant files:** `internal/match/`, `internal/report/`, `docs/trace-matching.md`
- **Dependencies:** v1.0, separate prioritization

### TD-019 — Characterize resource use beyond the v1 safety envelope

- **Description:** Measure capacity and algorithmic behavior beyond the finite byte/span/parent-depth defaults established by TD-036, without turning a local test-trace comparator into a production-scale trace backend.
- **Acceptance criteria:** Benchmarks remain synthetic; profiles identify any matcher hotspot above the supported defaults; proposed bound increases include memory/CPU evidence and safe failure behavior; no default changes are made from invented scale requirements.
- **Relevant files:** `internal/otlp/`, `internal/match/`, `pkg/tracedelta/`, `docs/privacy-and-security.md`
- **Dependencies:** v1.0, observed need, separate prioritization

### TD-020 — Research evidence-based source attribution

- **Description:** Explore linking findings to commit/source metadata explicitly present in telemetry, without guessing causality.
- **Acceptance criteria:** A design note defines trusted inputs, uncertainty, privacy impact, and non-goals; a prototype remains opt-in/experimental; no public capability claim is made without tests and representative evidence.
- **Relevant files:** `docs/decisions/`, `docs/product-spec.md`, future experimental package
- **Dependencies:** v1.0, separate prioritization

## Completed

### TD-037 — Publish v1.0.0

- **Outcome:** The approved candidate commit `c0e0047` passed GitHub CI and the hosted release rehearsal. PR #16 merged the verified tree, and the annotated `v1.0.0` tag points to the tested commit. The release workflow published five version-identifying binaries, a license notice file, and their checksum manifest. [Release](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0)
- **Acceptance checked:** Independent downloads verified all six SHA-256 entries and all five embedded version labels. The published Windows binary reported `tracedelta v1.0.0` and passed baseline self-comparison. The changelog and support policy record 1.x.

### TD-040 — Demonstrate a RAG retrieval regression

- **Outcome:** The offline example executes lexical retrieval and passes the selected excerpt to a deterministic generation stub. Both scenarios print the same answer and emit valid OTLP JSON containing only static span names, IDs, relationships, and timings. The baseline self-comparison returns `0`; skipping retrieval returns `1` with exactly one removed `rag.retrieve` span.
- **Acceptance checked:** Unit tests cover query matching, absence of payload text, deterministic replay, overwrite refusal, and the public comparison API. The Windows gate, focused race test, and built CLI replay passed.
- **Relevant files:** `examples/rag/`, `README.md`, `docs/current-state.md`

### TD-039 — Expose trace comparison over local MCP

- **Outcome:** Added `tracedelta mcp` and three typed, read-only tools using the official Go SDK and shared comparison pipeline. Tool responses use mandatory redaction, bounded deterministic evidence, and actionable errors. The gate uses the CLI policy.
- **Acceptance checked:** Handler tests cover comparison, inspection, and gate behavior, input failures, redaction, and limits. SDK in-memory tests cover schema discovery, fixture calls, wire redaction, and byte stability. A built-binary smoke verified all three tools over stdio. Native checks, race, lint, fuzz, generic CI, Action-entry, and release smokes passed. Agent setup and architecture are documented.
- **Relevant files:** `cmd/tracedelta/`, `internal/compare/`, `internal/mcp/`, `internal/diff/`, `pkg/tracedelta/`, `README.md`, `AGENTS.md`, `docs/`

### TD-038 — Demonstrate a measured MatterHarbor latency regression

- **Scope:** Capture the pinned case-list API on fictional data with a local OpenTelemetry Collector. Reuse the released Action and preserve reports before enforcing the result in a manual workflow.
- **Acceptance checked locally:** Two independent baseline requests passed. The slowed comparison reported only the case-list duration. A truncated capture produced tool error 2. Both completed comparisons produced HTML and JSON. Hosted execution and artifact upload await publication of the workflow.
- **Relevant files:** [Demo and reproduction](../examples/matterharbor/README.md), [workflow](../.github/workflows/matterharbor-demo.yml)

### TD-036 — Stabilize the v1.0 release candidate

- **Description:** Promote the proven v0.1 comparison slice to a finite v1-stable contract without adding new analyzers, while closing the public-API, untrusted-input, report-write, artifact-identity, and exact-tag validation gaps that block an honest v1.
- **Acceptance criteria:** An accepted ADR defines the 1.x compatibility boundary and explicit non-goals; `pkg/tracedelta` owns documented result/change types and constants verified from an external consumer package; each input is processed sequentially under documented configurable byte/span/parent-depth limits and zero-span captures fail closed; public writers detect short writes and safely render caller-constructed values; development and release binaries report their embedded version; the release workflow runs essential, race, fuzz, generic-CLI, and Action-entry checks on the exact checkout before publication; existing v0.1 fixtures and `tracedelta.report/v1` remain compatible; user, security, release, state, backlog, changelog, and session documentation agree; required Windows and release-candidate validation passes.
- **Outcome:** Accepted ADR 0003 and stabilized the existing comparison slice without adding an analyzer or changing `tracedelta.report/v1`. The public package now owns its documented comparison/change contract and preserves the prior nil no-finding result; each input is prepared sequentially under configurable 32 MiB, 10,000-span, and 1,024-parent-link defaults while the existing 64-level attribute limit remains; empty captures fail closed; parent validation is iterative and span matching retains a ready frontier; all public writers detect short writes and text controls are escaped; binaries report an embedded version. Release automation now validates an exact annotated clean checkout, inspects all five artifacts for the version, rejects non-SemVer labels, rechecks the remote tag before publication, and marks prereleases. Final Windows, race, fuzz, generic-CLI, Action-entry, module, public-API, benchmark, YAML, shell, and five-target checksum/version gates passed.
- **Relevant files:** `pkg/tracedelta/`, `internal/otlp/`, `internal/normalize/`, `internal/match/`, `internal/report/`, `cmd/tracedelta/`, `scripts/`, `.github/workflows/release.yml`, `README.md`, `ROADMAP.md`, `CHANGELOG.md`, `docs/`, `SECURITY.md`
- **Dependencies:** v0.1

### TD-035 — Add a public Go API tour example

- **Description:** Add a small, runnable, local-only HTTP server example that generates synthetic baseline and candidate OTLP JSON and demonstrates every exported `pkg/tracedelta` function in one inspectable workflow.
- **Acceptance criteria:** The example uses `DefaultOptions`, `Compare`, `CompareFiles`, `WriteText`, `WriteJSON`, and `WriteHTML`; demonstrates `Comparison.HasDifferences` and typed change data; generates all inputs and reports in a caller-selected new directory; uses only loopback networking, bounded HTTP reads/timeouts, synthetic data, and standard-library dependencies; tests cover deterministic snapshots, server error behavior, public API coverage, and artifact contents; its README explains each API call and the limits of the hand-written trace generator; root/current-state documentation links the example; repository validation passes.
- **Outcome:** Added a standard-library public API tour with a temporary loopback fixture server, deterministic baseline/candidate OTLP generation, two-second client timeout, 1 MiB response bound, caller-selected exclusive output directory, reader/file comparison equivalence check, typed finding summary, and text/JSON/HTML artifacts. The documented local output path is ignored so trying the example does not dirty the repository. The synthetic scenario demonstrates added, removed, status, `error.type`, and latency findings plus ID/time normalization and built-in/caller redaction. Focused tests cover deterministic valid snapshots, 404/405 behavior, oversize rejection, all exported functions and artifacts, five exact findings, redaction, script-free HTML, and overwrite refusal; the repository-native Windows gate and full race suite pass all eleven packages.
- **Relevant files:** `.gitignore`, `examples/api-tour/`, `README.md`, `docs/current-state.md`, `docs/tasks.md`, `docs/session-log.md`
- **Dependencies:** v0.1

### TD-034 — Publish the 45–60 second demonstration

- **Description:** Record and publish a concise demonstration of the versioned binary and deliberately regressed pull-request workflow.
- **Acceptance criteria:** The recording is 45–60 seconds, shows the inputs, terminal regression result, JSON/HTML artifacts, and failing Action without exposing personal data; a short transcript and reproducible command sequence accompany it; the README links the final asset.
- **Outcome:** Published a silent 52-second 1280×720 WebM as a v0.1.0 release asset. It uses only synthetic data and shows the baseline/candidate spans, exact four terminal findings, schema-versioned JSON and standalone HTML artifacts, and PR #7's green normal checks plus intentionally failing `compare-example` job. Added a timestamped on-screen transcript, public-branch reproduction commands, deterministic local recording source, finite-duration validator, README/release links, and retained MIT license for the local WebM metadata helper.
- **Relevant files:** `README.md`, `docs/demo.md`, `docs/demo/`, `scripts/record-demo.ps1`, `examples/regression-app/`
- **Dependencies:** TD-031, TD-033

### TD-033 — Publish versioned v0.1 binaries

- **Description:** Add tag-driven release automation for Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 binaries plus SHA-256 checksums.
- **Acceptance criteria:** Artifact naming is documented; a dry run builds all five targets; tags matching `v*` create a GitHub Release with binaries and checksums; the workflow uses least privilege and pinned official actions; no signing, package manager, SBOM, or container promise is implied for v0.1.
- **Outcome:** Squash-merged green foundation PR #6, ran the read-only `v0.1.0-test` workflow from `main`, and verified its exact six-file bundle. Pushed annotated tag `v0.1.0`; tag workflow run `29867939602` built five targets, verified checksums before and after artifact transfer, and published the non-draft GitHub Release. Independently downloaded all six binary/checksum assets, verified every SHA-256 entry, and ran the public Windows binary successfully. The workflow remains least-privilege and all official actions are pinned.
- **Relevant files:** `.github/workflows/release.yml`, `scripts/build-release.sh`, `scripts/build-release.smoke.sh`, `docs/release-process.md`, `README.md`, `CHANGELOG.md`
- **Dependencies:** TD-032

### TD-032 — Complete the v0.1 verification matrix

- **Description:** Add the integration, race, and focused fuzz coverage needed to make the completed release workflow trustworthy without duplicating unit-test coverage.
- **Acceptance criteria:** End-to-end CLI and Action smoke tests cover pass/regression/tool-error outcomes and report consistency; `go test -race ./...` passes; bounded fuzz smoke runs cover parser input, matcher determinism, and reporter escaping; the release checklist names exact commands and expected outcomes.
- **Outcome:** Added focused arbitrary-byte parser, trace-order matcher determinism, and cross-format reporter escaping fuzz targets plus a bounded two-second-per-target smoke script and Make target. Expanded the Action entry smoke and actual local composite-Action CI to cover pass `0`, regression `1`, tool/input `2`, all three non-empty reports, structured outputs, and report-policy consistency. The release checklist now names exact commands and required outcomes.
- **Relevant files:** `internal/otlp/parser_fuzz_test.go`, `internal/match/match_fuzz_test.go`, `internal/report/report_fuzz_test.go`, `scripts/fuzz-smoke.sh`, `scripts/run-action.smoke.sh`, `.github/workflows/ci.yml`, `Makefile`, `docs/development.md`, `docs/release-process.md`
- **Dependencies:** TD-013, TD-015, TD-031

### TD-031 — Add the deliberately regressed example pull request

- **Description:** Add a small synthetic example application and a public pull request whose intentional regression exercises added/removed spans, an error change, and a latency regression through the reusable Action.
- **Acceptance criteria:** The application emits deterministic synthetic OTLP JSON without external services or secrets; baseline and candidate collection is reproducible; the linked pull request fails for the documented reasons and preserves all three report formats; maintainers can reset/replay the demonstration without rewriting history.
- **Outcome:** Added a deterministic standard-library Go example that emits synthetic OTLP/HTTP JSON with no network or secret. The fork-safe workflow regenerates baseline and candidate artifacts from their exact commits, executes the trusted base Action, uploads all three reports, and then enforces the result. Public draft [PR #7](https://github.com/ArinF1/TraceDelta/pull/7) changes only the scenario and its contract test; normal Linux/Windows CI passes, the example comparison fails with the promised four findings, and the retained artifact contains non-empty text, JSON, and HTML reports. After the foundation rebase, the isolated scenario was replayed as commit `8d6b247`; fresh artifact `8510863623` proves the two-file PR remains reproducible without unrelated ancestry.
- **Relevant files:** `examples/regression-app/`, `.github/workflows/example-regression.yml`, `action.yml`, `README.md`
- **Dependencies:** TD-015

### TD-015 — Provide GitHub Actions integration

- **Description:** Package TraceDelta as a reusable GitHub Action for comparing caller-supplied baseline and candidate trace artifacts.
- **Acceptance criteria:** `action.yml` has documented inputs/outputs and executes the version of TraceDelta at the pinned Action ref; a sample workflow uploads or summarizes safe reports, distinguishes exit `1` from `2`, works for fork pull requests, and requests no write permission or secret.
- **Outcome:** Added a source-pinned composite Action with required baseline/candidate inputs, finite latency/redaction inputs, structured outcome/exit/report outputs, a bounded shell entry point, and local composite-Action CI coverage. Completed comparisons preserve JSON/HTML artifacts while tool/input failures return `2` without reports. The copyable `pull_request` example uses `contents: read`, no secret, no persisted checkout credential, and an explicit post-upload gate that distinguishes regression `1` from failure `2` for untrusted forks.
- **Relevant files:** `action.yml`, `scripts/run-action.sh`, `scripts/run-action.smoke.sh`, `.github/workflows/ci.yml`, `examples/github-action/`, `docs/github-action.md`, `README.md`, `docs/privacy-and-security.md`
- **Dependencies:** TD-014

### TD-014 — Document and test generic CI usage

- **Description:** Define a headless artifact-to-comparison workflow that treats exit codes and reports correctly in generic CI.
- **Acceptance criteria:** A copyable example distinguishes regression code `1` from tool failure `2`; it preserves selected reports as artifacts without logging raw traces; a smoke test exercises the documented invocation; troubleshooting covers missing/invalid artifacts.
- **Outcome:** Added a provider-neutral shell wrapper that accepts a built binary and two existing artifacts, requires a fresh report directory, creates equivalent JSON/HTML reports without printing their contents, preserves comparison exits `0`/`1`, maps input/tool/report failures to `2`, checks report presence and result agreement, and removes partial output. Added copyable gate/upload guidance, missing/invalid-artifact troubleshooting, a real-binary smoke covering pass/regression/invalid/missing outcomes, and a Linux CI step that runs it.
- **Relevant files:** `scripts/ci-compare.sh`, `scripts/ci-compare.smoke.sh`, `examples/ci/README.md`, `.github/workflows/ci.yml`, `docs/cli-spec.md`, `docs/privacy-and-security.md`, `README.md`
- **Dependencies:** TD-011, TD-013

### TD-013 — Finalize bounded CLI and output-file policy

- **Description:** Support only the v0.1 flags for latency thresholds, additional redacted attribute keys, report format, output destination, and explicit overwrite.
- **Acceptance criteria:** Defaults and repeated-key behavior are documented/tested; unknown flags fail helpfully; options are passed without globals; `--output` refuses accidental overwrite unless `--force` is supplied; no configuration-file or arbitrary rule/plugin syntax is added.
- **Outcome:** Finalized the finite CLI around baseline/candidate, `20%`/`10ms` thresholds, repeatable narrowing-only `--redact-attribute`, text/JSON/HTML, `--output`, and explicit `--force`. Reports render fully before destination creation; new files use exclusive creation, existing files remain unchanged without force, input paths and existing aliases are forbidden output targets, parse/render failures create no new artifact, short writes fail, and output success preserves comparison exit `0`/`1`. Unknown/config-style flags and empty redaction keys fail helpfully.
- **Relevant files:** `cmd/tracedelta/`, `pkg/tracedelta/`, `docs/cli-spec.md`, `docs/privacy-and-security.md`, `examples/basic/README.md`
- **Dependencies:** TD-010, TD-012, TD-016

### TD-012 — Add a standalone HTML report

- **Description:** Produce a basic self-contained HTML report from the same comparison result.
- **Acceptance criteria:** `--format html` works without external assets; trace-derived content is HTML-escaped; ordered findings/counts match text and JSON; the report opens offline; representative output is visually reviewed and tested.
- **Outcome:** Added buffered `html/template` reporting through the report package, public API, and `--format html`. One responsive semantic document contains inline CSS, no scripts or external resources, shared input/count/finding/evidence order, explicit pass/differences presentation, contextual escaping, and a useful empty state. Structural, escaping, redaction, public, CLI, and exit-policy tests pass; actual generated output was visually reviewed in offline desktop and responsive Edge renders.
- **Relevant files:** `internal/report/html.go`, `internal/report/html_test.go`, `pkg/tracedelta/`, `cmd/tracedelta/`, `README.md`, `docs/cli-spec.md`, `docs/privacy-and-security.md`
- **Dependencies:** TD-011

### TD-011 — Add versioned JSON reporting

- **Description:** Render the shared comparison result as deterministic machine-readable JSON.
- **Acceptance criteria:** `--format json` works; schema version, input metadata, summary, ordered findings, evidence, and result policy are documented; golden/schema tests verify stable encoding and escaping; exit codes match text output.
- **Outcome:** Added buffered `tracedelta.report/v1` JSON output through the report package, public Go API, and `--format json`. The uniform schema contains input paths, summary/finding counts, explicit no-differences/differences status and exit code, ordered safe span identity, evidence presence/value, and duration policy. Golden, escaping, no-partial-write, redaction, CLI order, and pass/regression tests lock the contract; tool errors remain exit `2` without a successful report object.
- **Relevant files:** `internal/report/json.go`, `internal/report/json_test.go`, `pkg/tracedelta/`, `cmd/tracedelta/`, `docs/json-report-schema.md`, `docs/cli-spec.md`
- **Dependencies:** TD-008, TD-010, TD-016

### TD-010 — Strengthen latency comparison policy

- **Description:** Require candidate latency increases to meet configurable relative and absolute tolerances and define zero/short-span behavior.
- **Acceptance criteria:** Boundary equality, decreases, zero baselines, short spans, and large regressions are tested; both thresholds must be met; finding evidence includes safe before/after durations and effective thresholds; defaults are `20%` and `10ms`; CLI syntax is documented.
- **Outcome:** Added a non-negative absolute duration threshold alongside the existing finite relative ratio, with `20%`/`10ms` public and CLI defaults and a new `--duration-threshold-absolute` Go-duration flag. Both boundaries must be met; equality passes; zero baselines still require the absolute minimum; decreases/equality never report; either side can be disabled with zero. Duration findings carry safe before/after durations and both effective thresholds, and terminal output renders that policy deterministically.
- **Relevant files:** `internal/diff/`, `internal/report/`, `cmd/tracedelta/`, `pkg/tracedelta/`, `README.md`, `docs/cli-spec.md`
- **Dependencies:** TD-007

### TD-008 — Finalize v0.1 error findings

- **Description:** Produce typed findings for error-state changes using span status and the safe `error.type` attribute; never use error messages or exception stack traces as evidence.
- **Acceptance criteria:** OK-to-error, error-to-OK, changed `error.type`, unchanged error, and missing evidence are tested; findings have stable kinds/order and safe before/after evidence; existing status behavior remains compatible or is documented.
- **Outcome:** Preserved status transitions as one compatible `status` finding and added a separate typed `error.type` finding only when both matched spans remain in `ERROR`. String error types are normalized as safe diff evidence but excluded from match identity; non-string types are missing evidence; caller redaction takes precedence. Comparison values distinguish missing, empty, and present evidence; the terminal report escapes values and never receives status messages or exception content.
- **Relevant files:** `internal/diff/`, `internal/model/`, `internal/normalize/`, `internal/report/`, `pkg/tracedelta/`, `docs/`
- **Dependencies:** TD-007, TD-016

### TD-016 — Enforce early attribute redaction

- **Description:** Redact built-in credential/personal-data attribute keys and caller-supplied denylisted keys before matching evidence or findings are constructed.
- **Acceptance criteria:** Sensitive primitive and nested values cannot reach comparison results, text/JSON/HTML output, or covered diagnostics; deny rules override the fixed safe evidence set; replacement is deterministic; defaults cover common credential and personal-data keys; documentation states residual risk without claiming anonymization.
- **Outcome:** Added an immutable post-parse redaction stage that removes conservative case-insensitive credential/personal-data keys from span, resource, scope, and recursive key/value-list attributes before normalization. Go callers can add exact denied keys; caller rules override safe evidence keys and clear derived `service.name` when applicable. Tests cover common defaults, nested arrays/lists, deterministic removal, non-mutation, safe-key precedence, sanitized comparison/text results, and value-free option diagnostics. Future JSON/HTML reporters remain constrained to the sanitized comparison model.
- **Relevant files:** `internal/redact/`, `internal/model/`, `pkg/tracedelta/`, `internal/report/`, `docs/privacy-and-security.md`, `docs/architecture.md`
- **Dependencies:** TD-018

### TD-018 — Complete the realistic v0.1 OTLP JSON profile

- **Description:** Accept either one OTLP/HTTP JSON `ExportTraceServiceRequest` object or a trace-only OTLP File Exporter JSON Lines stream rather than expanding toward universal vendor compatibility.
- **Acceptance criteria:** Synthetic fixtures cover multiple JSONL records, multiple resource/scope groups and traces, canonical enum/integer encodings, nested `AnyValue` values, events, and links; record order is irrelevant; accepted unused data cannot become report evidence; unknown safe fields remain tolerated; mixed telemetry/vendor envelopes fail actionably; fixture provenance is documented.
- **Outcome:** Added multi-record trace-only JSONL parsing and a synthetic File Exporter fixture; recursive array/key/value-list attributes with a 64-level depth bound; event and link field validation with deliberately discarded payloads; deterministic cross-record merging independent of record order; cross-record duplicate detection; actionable rejection of recognized non-trace signals and common outer envelopes; and tests proving composite values cannot enter matching evidence.
- **Relevant files:** `testdata/`, `internal/otlp/`, `internal/model/`, `internal/normalize/`, `pkg/tracedelta/`, `docs/`
- **Dependencies:** TD-004, TD-030

### TD-007 — Match spans structurally and semantically

- **Description:** Pair spans inside matched traces using parent context, service/name/kind, semantic attributes, and deterministic sibling occurrence order.
- **Acceptance criteria:** Repeated span names under different parents pair correctly; no span is reused; reordering does not change results; ambiguity is surfaced without leaking unsafe attributes; added/removed spans remain correct.
- **Outcome:** Replaced trace-local exact occurrence matching with parent-aware one-to-one span matching. Top-level and descendant groups use service/name/kind plus fixed safe attributes and matched-parent context; distinguishable repeated siblings use normalized start/order evidence; unique reparented spans pair through an explicit relationship fallback; candidates cannot be reused; unmatched spans remain added/removed; and indistinguishable duplicates return typed value-free errors.
- **Relevant files:** `internal/match/`, `pkg/tracedelta/`, `docs/trace-matching.md`, `docs/architecture.md`, `docs/current-state.md`
- **Dependencies:** TD-006

### TD-006 — Match corresponding traces

- **Description:** Pair baseline and candidate traces using normalized root operation, service, kind, route, safe stable attributes, and deterministic occurrence handling.
- **Acceptance criteria:** Unambiguous trace pairs, added/removed traces, repeated trace operations, reordered input, and ambiguous candidates are tested; raw generated IDs are not cross-run identity; every match records non-sensitive explainable evidence.
- **Outcome:** Added a deterministic trace-match stage that groups by normalized root identity, pairs unique exact structures before mutual unique-best structural overlaps, records only signal categories and overlap counts as evidence, treats unmatched trace spans as added/removed, and returns a typed non-sensitive error for unresolved repeated-trace ambiguity. The temporary span handoff now matches by trace-local rather than snapshot-global occurrence. Regenerated IDs, duration/status changes, and input order do not establish trace identity.
- **Relevant files:** `internal/match/`, `pkg/tracedelta/`, `docs/trace-matching.md`, `docs/architecture.md`, `docs/current-state.md`
- **Dependencies:** TD-005, TD-030

### TD-030 — Lock the v0.1 release scope

- **Description:** Replace the open-ended v0.1 capability list with a finite release contract covering realistic OTLP JSON input, deterministic span comparison, safe reports, CI/release packaging, a reproducible regressed example, and a 45–60 second demonstration.
- **Acceptance criteria:** The product specification, architecture, roadmap, and backlog agree on the required v0.1 capabilities and explicit non-goals; each remaining release deliverable has a bounded task and dependency order; current behavior is not presented as complete; an accepted ADR records the compatibility and security boundary.
- **Outcome:** Accepted ADR 0002 and aligned the product, architecture, roadmap, CLI/privacy/release guidance, current state, and backlog around a finite contract: official OTLP/HTTP JSON plus trace-only File Exporter JSONL; deterministic trace/span matching; added/removed/error/latency findings; early denylist redaction; terminal/JSON/HTML reports; a reusable Action and regressed example PR; useful unit/integration/race/fuzz gates; five binary targets with checksums; and a 45–60 second demonstration. Deferred broader semantic and hosted capabilities beyond v0.1.
- **Relevant files:** `README.md`, `ROADMAP.md`, `docs/product-spec.md`, `docs/architecture.md`, `docs/current-state.md`, `docs/tasks.md`, `docs/decisions/`
- **Dependencies:** TD-005

### TD-001 — Establish repository and project memory

- **Description:** Create the open-source repository structure, community documentation, architecture/product contracts, ADR process, and persistent agent instructions.
- **Acceptance criteria:** Required files are useful rather than empty; project state, task backlog, session log, roadmap, contribution/security policies, and publication placeholders are explicit; a new session can identify current behavior and next work from files alone.
- **Relevant files:** `AGENTS.md`, `README.md`, `docs/`, root community files, `.github/`
- **Dependencies:** none

### TD-002 — Implement the comparison vertical slice

- **Description:** Build a local CLI that parses two simplified OTLP-compatible JSON fixtures and reports added/removed spans, status changes, and thresholded duration increases.
- **Acceptance criteria:** Required arguments and threshold/format behavior work; malformed input is contextual; output ordering is deterministic; process results map to exit codes `0`, `1`, and `2`; the sample demonstrates every required initial change.
- **Relevant files:** `cmd/tracedelta/`, `internal/`, `pkg/tracedelta/`, `testdata/`
- **Dependencies:** TD-001

### TD-003 — Add baseline verification workflow

- **Description:** Cover the slice with tests and provide consistent formatting, test, vet, build, and example commands locally and in CI.
- **Acceptance criteria:** Parser/diff/order/exit behavior tests pass; `gofmt`, `go test ./...`, `go vet ./...`, and CLI build are checked; the example's expected difference exit is verified; the initial CI foundation has no release publishing.
- **Relevant files:** Go test files, `Makefile`, `scripts/check.sh`, `.github/workflows/ci.yml`
- **Dependencies:** TD-002

### TD-004 — Expand OTLP JSON parsing

- **Description:** Replace the simplified-only parser boundary with a strongly typed, documented subset of real OTLP JSON resource spans, scope spans, spans, statuses, and typed attributes while retaining the existing fixture as a compatibility case.
- **Acceptance criteria:** Representative synthetic OTLP JSON parses into domain values; unknown safe fields are tolerated; malformed required fields and unsupported value forms produce contextual errors; parser tests cover empty, malformed, and nested inputs; supported/unsupported schema details are documented.
- **Outcome:** Added canonical numeric enum support, exact string/number decoding for 64-bit values, primitive type-preserving attributes, resource/scope context, safe unknown-field tolerance, nonzero ID validation, a representative fixture, and contextual rejection of events, links, arrays, key-value lists, and invalid values. The original symbolic-enum fixtures remain compatible.
- **Relevant files:** `internal/otlp/`, `internal/model/`, `internal/normalize/`, `testdata/`, `README.md`, `docs/architecture.md`, `docs/cli-spec.md`, `docs/current-state.md`
- **Dependencies:** TD-002, TD-003

### TD-005 — Implement deterministic normalization

- **Description:** Canonicalize nondeterministic IDs, timestamps, ordering, durations, and selected attributes without mutating parsed input.
- **Acceptance criteria:** Equivalent traces with different generated IDs/timestamps normalize identically; parent relationships survive ID removal; duration tolerance is typed/configurable; repeated runs produce byte-equivalent normalized fixtures; boundary cases have tests.
- **Outcome:** Added a trace-preserving canonical model with root/internal/external parent references, dense relative start ranks, structural ordering independent of input arrays and raw IDs, a non-negative typed duration bucket, and a sorted typed projection of selected HTTP/RPC attributes. Paired fixtures and unit/integration tests demonstrate byte-equivalent repeated runs, non-mutation, malformed-parent handling, boundary behavior, and unchanged comparison compatibility.
- **Relevant files:** `internal/normalize/`, `internal/model/`, `internal/match/`, `pkg/tracedelta/`, `testdata/`, `README.md`, `docs/architecture.md`, `docs/trace-matching.md`, `docs/cli-spec.md`, `docs/current-state.md`
- **Dependencies:** TD-004

### TD-029 — Add bounded native Windows validation

- **Description:** Provide a repository-native Windows verification entry point that runs required checks serially with bounded child-process waits, while documenting how automation must resume yielded command cells instead of misreporting them as hung Go commands.
- **Acceptance criteria:** A PowerShell check script runs formatting, tests, vet, and build serially from any working directory; it uses the normal shared Go cache, applies a configurable positive timeout to each Go command, reports child failures/timeouts contextually, cleans temporary build output, and leaves no spawned child running after a timeout; tests exercise successful, failing, and timed-out child processes; Windows development and agent guidance distinguish an orchestration yield from a process hang; the exact nested `go vet ./...` invocation and the new check entry point complete successfully; existing repository validation remains green.
- **Outcome:** Added a PowerShell 5.1 check entry point with serial formatting, test, vet, and build steps; deterministic first-match application resolution when PATH contains duplicates; a repository mutex; configurable per-command bounds; gated kill-on-close Windows Job Objects that prove the full process tree is empty before timeout cleanup succeeds; normal shared-cache behavior; contextual failures; temporary-build cleanup; focused resolution, success, failure, start-gate, timeout-tree, path, and lock tests; and a least-privilege Windows CI job. Corrected the prior diagnosis: yielded automation cells require their wait operation and do not by themselves show a hung Go process.
- **Relevant files:** `scripts/`, `.github/workflows/ci.yml`, `AGENTS.md`, `README.md`, `CHANGELOG.md`, `docs/development.md`, `docs/current-state.md`, `docs/session-log.md`
- **Dependencies:** TD-003

### TD-026 — Configure canonical GitHub repository metadata

- **Description:** Replace the temporary repository, Go module, and code-owner values with the canonical private GitHub repository metadata while tracking the then-unresolved security contact separately.
- **Acceptance criteria:** Repository links use `ArinF1/TraceDelta`; the Go module and imports use `github.com/ArinF1/TraceDelta`; `CODEOWNERS` assigns `@ArinF1`; the security contact is explicitly handed off to TD-027; tests, vet, build, commit, and push succeed.
- **Relevant files:** `go.mod`, Go imports, `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `.github/`, `docs/current-state.md`, `docs/session-log.md`
- **Dependencies:** TD-001, TD-003

### TD-027 — Configure the monitored security contact

- **Description:** Replace the pre-publication security-address placeholder with the dedicated monitored TraceDelta security mailbox.
- **Acceptance criteria:** Active security and privacy documentation consistently names `tracedelta.security@gmail.com`; no active publication warning references the old placeholder; historical append-only records remain accurate; repository checks, commit, and push succeed.
- **Relevant files:** `README.md`, `SECURITY.md`, `CHANGELOG.md`, `docs/privacy-and-security.md`, `docs/current-state.md`, `docs/session-log.md`
- **Dependencies:** TD-001, TD-026

### TD-028 — Publish and harden the GitHub repository

- **Description:** Publish the canonical repository and configure the minimum public-project security, CI, metadata, and default-branch controls.
- **Acceptance criteria:** GitHub publicly exposes `ArinF1/TraceDelta`; the repository description is accurate; CI succeeds on `main`; an active `main-protection` ruleset requires pull requests and CI while blocking deletion and force pushes; private vulnerability reporting, Dependabot security features, secret scanning, and push protection are enabled; project memory records the publication state without inventing a release.
- **Relevant files:** GitHub repository settings, `.github/workflows/ci.yml`, `CHANGELOG.md`, `docs/current-state.md`, `docs/session-log.md`
- **Dependencies:** TD-026, TD-027

## Explicitly out of scope for v1.0

### TD-021 — Hosted trace database or service

- **Description:** Operating a multi-user backend, database, or managed trace-storage service is deferred beyond v1.
- **Acceptance criteria:** No database/runtime service dependency enters v1; any future proposal requires a threat model, operating model, and ADR based on demonstrated local-tool need.
- **Relevant files:** `docs/product-spec.md`, `docs/architecture.md`, `ROADMAP.md`
- **Dependencies:** Reliable local v1 semantics and separate approval

### TD-022 — Web dashboard or frontend application

- **Description:** An interactive hosted/local web UI is deferred; v1 reports remain terminal, JSON, and standalone HTML artifacts.
- **Acceptance criteria:** No frontend framework/server is added for v1; a future proposal must identify a workflow that standalone reports cannot satisfy.
- **Relevant files:** `docs/product-spec.md`, `ROADMAP.md`
- **Dependencies:** Phase 3 report completion and separate approval

### TD-023 — Application execution and telemetry collection

- **Description:** Automatically building/running applications or operating an OpenTelemetry collector is outside the comparison tool's v1 boundary.
- **Acceptance criteria:** v1 accepts user-supplied exports only; integration docs state the boundary; any future runner design treats untrusted code execution as a separate security product surface.
- **Relevant files:** `docs/product-spec.md`, `docs/privacy-and-security.md`, `examples/`
- **Dependencies:** Separate product/security decision

### TD-024 — Probabilistic or AI-generated findings

- **Description:** Non-deterministic inference is deferred until deterministic semantic rules and evidence contracts are mature.
- **Acceptance criteria:** v1 findings remain deterministic and rule/evidence based; future experiments cannot affect default exit policy without an explicit ADR and validation plan.
- **Relevant files:** `docs/architecture.md`, `docs/product-spec.md`, future ADR
- **Dependencies:** Phase 2 completion and separate approval

### TD-025 — Metrics and log comparison

- **Description:** Comparing OpenTelemetry metrics or logs is outside the v1 trace-focused scope.
- **Acceptance criteria:** No metrics/log parser or diff rules are added in v1; future scope requires separate product requirements and domain models rather than overloading trace concepts.
- **Relevant files:** `docs/product-spec.md`, `ROADMAP.md`
- **Dependencies:** Trace v1 completion and separate approval
