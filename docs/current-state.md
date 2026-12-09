# Current state

Last updated: 2026-12-09

## Current version

`v1.0.0` — current stable release, published and independently verified on 2026-12-09. [GitHub Release](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0)

The repository uses Go 1.26, the newest stable Go version available when the project was initialized. Its canonical module path is `github.com/ArinF1/TraceDelta`.

## What currently works

- A local `tracedelta compare` command accepts required baseline and candidate fixture paths.
- `tracedelta mcp` serves three read-only stdio tools. They return bounded comparison summaries, detailed redacted evidence for a selected changed span, and the existing CLI gate verdict. The README includes Codex, Claude Code, and Cursor setup.
- Root `tracedelta version` and `tracedelta --version` paths report `dev` for development builds or the full label embedded by the release builder.
- A strongly typed parser reads one OTLP/HTTP JSON request object or a trace-only OTLP File Exporter JSONL stream, accepts multiple records/resources/scopes/traces, canonical numeric enums, and exact 64-bit string/number forms, and retains the original symbolic-enum fixtures as compatibility cases.
- Primitive and recursive array/key-value-list attribute types plus resource/scope context are preserved with a 64-level depth limit. Events and links are validated, then their unused payloads are discarded before normalization or evidence construction.
- Safe unknown OTLP message fields are ignored; malformed required fields, zero IDs, duplicate spans across records, invalid values, recognized non-trace signals, and common vendor outer envelopes return contextual errors.
- Each input defaults to at most 32 MiB and 10,000 aggregate spans; parser reads stop at the byte maximum plus one detection byte, spans are counted across all JSONL records, and positive typed Go overrides can adjust either bound.
- A dedicated post-parse stage deep-copies snapshots and recursively removes conservative built-in credential/personal-data keys plus caller-supplied case-insensitive exact keys before normalization; deny rules override safe evidence keys and can clear derived service identity.
- Deterministic normalization preserves trace boundaries, resolves root/internal/missing-external parent state before removing raw IDs, replaces absolute timestamps with dense trace-local order, and canonically orders traces and sibling subtrees without using input-array order.
- Parent graphs are checked iteratively for cycles and a default maximum of 1,024 parent links before recursive canonicalization; positive Go overrides are explicit.
- A typed Go option can floor durations to a non-negative `time.Duration` bucket; zero is the default and preserves exact durations before the separate combined latency thresholds.
- The stable normalization projection sorts and type-tags `http.request.method`, `http.route`, `rpc.method`, and `rpc.service`; parsed input is not mutated and retains all supported attributes.
- Deterministic trace matching groups by normalized root operation/service/kind/safe attributes, pairs unique exact structures or mutual unique structural overlaps, records non-sensitive evidence, and returns a typed ambiguity error instead of guessing.
- Parent-aware span matching pairs top-level spans and descendants by service/name/kind, safe attributes, matched-parent context, and distinguishable sibling order without reusing candidates; unique relationship changes use an explicit fallback.
- Parent-aware matching retains a ready frontier of newly eligible children rather than rescanning every span at every graph depth.
- Added and removed traces feed all of their spans into the existing findings; unmatched spans inside paired traces remain added/removed, and indistinguishable siblings return a typed non-sensitive ambiguity error.
- The comparison detects added spans, removed spans, status transitions, safe string `error.type` changes between matched error spans, and duration increases that meet configurable relative and absolute thresholds together.
- Text, `tracedelta.report/v1` JSON, and standalone offline HTML reporters produce the same deterministically ordered summaries, findings, evidence, and pass/differences policy. JSON uses standard encoding; HTML uses contextual escaping, inline CSS, and no scripts/external assets.
- Public report writers reject nil-error short writes and text rendering control-escapes caller-constructed kind/status/duration values.
- Process outcomes distinguish no differences (`0`), behavioral differences (`1`), and invocation/input failures (`2`).
- A parsed baseline or candidate containing no spans is an input failure, preventing a broken capture from passing as an equal comparison.
- `pkg/tracedelta` owns documented `Comparison`, `Change`, `ChangeKind`, `ChangeField`, constants, limits, and methods; an external consumer test exercises only the public import path.
- A reusable composite GitHub Action builds TraceDelta from its pinned Action source, accepts caller-supplied artifacts plus finite latency/redaction inputs, exposes structured outcome/report outputs, and preserves reports for completed exit `0`/`1` comparisons while failing tool/input exit `2` without partial artifacts.
- A deterministic synthetic example application emits OTLP/HTTP JSON without services or secrets. Its pull-request workflow regenerates exact base/candidate artifacts, uses the trusted base Action, and public draft PR #7 demonstrates the four v0.1 finding categories while retaining text, JSON, and HTML reports.
- The [MatterHarbor demo](../examples/matterharbor/README.md) captures the real case-list server span and its PostgreSQL child. In the verified local replay, the v0.1.0 Action entry point returned comparison code 0 for the control and 1 for the delayed handler (6.71 ms baseline, 1,016.55 ms candidate). Truncated OTLP returned 2. The manual workflow passed actionlint. Hosted execution and artifact upload remain unverified for this demo.
- A separate public Go API tour starts a temporary loopback fixture server, fetches bounded deterministic synthetic snapshots, demonstrates every exported `pkg/tracedelta` function plus typed comparison data, and writes inspectable text, JSON, and HTML artifacts into a caller-selected new directory.
- The [RAG example](../examples/rag/README.md) runs offline lexical retrieval and a deterministic generation stub. The baseline and bypassed runs print the same answer, while the trace comparison reports a single removed `rag.retrieve` span.
- Focused fuzz targets cover arbitrary parser input, trace-order-independent matcher output, and terminal/JSON/HTML reporter escaping. CI runs bounded fuzz smoke plus actual composite-Action pass, regression, and tool-error paths with cross-format outcome checks.
- The published v0.1.0 GitHub Release contains five `CGO_ENABLED=0` Linux/macOS/Windows binaries and a SHA-256 manifest. The tag workflow builds once in a read-only job, verifies the bundle before and after transfer, and grants write permission only to its tag-gated publish job.
- The release builder embeds the full requested SemVer label in every binary; the smoke inspects all five cross-built files and executes the native artifact. Tag publication requires an annotated tag whose peeled commit matches the tested checkout, rejects validation-created worktree changes, rechecks the remote target before release creation, and marks prerelease labels.
- A published 52-second 1280×720 WebM demonstrates the synthetic inputs, exact terminal findings, JSON/HTML artifacts, and deliberately failing PR #7 Action. A timestamped transcript, public-branch replay commands, and deterministic local recording source accompany it.
- A provider-neutral CI wrapper creates JSON and HTML artifacts in a fresh directory without logging report contents, preserves completed comparison exits `0`/`1`, maps missing/invalid/tool/report failures to `2`, and removes partial output; its real-binary smoke runs in Linux CI.
- Synthetic fixtures demonstrate one unchanged span, one added span, one removed span, one status change, one meaningful duration increase, and equivalent reordered runs under an explicit duration bucket.
- Unit tests exercise parsing, normalization invariants and boundaries, supported diff behavior, ordering, and CLI exit mapping.
- Project documentation, local check entry points, and GitHub Actions CI configuration establish a maintainable repository baseline.
- A Windows PowerShell 5.1 check entry point runs formatting verification, tests, vet, and CLI build serially under a repository mutex; every native child is enrolled in a bounded kill-on-close Windows Job Object, and focused tests exercise success, failure, timeout cleanup, and lock contention.
- The security policy publishes the dedicated monitored contact `tracedelta.security@gmail.com` for private vulnerability reports.
- The canonical GitHub repository is public, its `main` CI workflow is passing, and an active `main-protection` branch ruleset is configured.

## Intentionally not implemented

- Universal OTLP JSON, protobuf-binary, mixed-signal, or arbitrary vendor-exporter compatibility beyond the documented trace-only profile.
- Changed service-call, error-attribute, database-shape, or relationship rules.
- General CLI configuration files, CLI duration-bucket syntax, custom evidence allowlists, or per-rule regression policy beyond the two latency thresholds.
- GitHub pull-request comment/check APIs beyond normal Action outputs and artifacts.
- Remote trace storage, a database, a web application, or telemetry collection.
- Artifact signing, package-manager publication, an SBOM, or a container image.

## Known limitations

- The parser supports a tested trace-only profile rather than arbitrary collector/file-exporter output: one OTLP/HTTP JSON object or a JSONL stream of `TracesData` records.
- The parser accepts syntactically valid empty envelopes, but the public comparison rejects either baseline or candidate when it contains no spans. Omitted resource/scope context remains accepted, so spans without `service.name` compare under an empty service key.
- Event/link payloads are validated but deliberately not retained because v1 has no event/link comparison rule. Nested values are retained in parsed memory but composite values are excluded from matching evidence.
- The trace matcher deliberately rejects indistinguishable repeated traces; configurable ambiguity policy and richer diagnostics are deferred to TD-017.
- Relationship changes are deliberately preserved as span pairs but do not produce a v1 finding; general relationship findings remain after v1.
- `error.type` is trusted as an explicitly safe semantic-convention value unless callers deny it; non-string values are treated as missing, and status/exception messages are never evidence.
- Every supported detected difference currently produces exit code `1`; severities and selective regression gates are not available.
- All three formats write to standard output by default or to a new `--output` file; existing files require `--force`, and input files are never valid output targets.
- Key-based redaction is not anonymization: custom sensitive values under unknown keys and sensitive non-attribute fields remain possible, and source trace files are unchanged on disk.
- MCP masks free-form attribute values and parser diagnostics. Operation labels are visible, so MCP captures should use sanitized, static span names. Clients can include selected evidence in model context.
- The default 32 MiB/10,000-span/64-attribute-depth/1,024-parent-link envelope targets representative test traces, not arbitrary production exports. Raising typed Go limits deliberately increases memory, CPU, or recursion exposure.
- v0.1.0 is experimental. Its published binaries are checksum-verified but unsigned, and there is no package-manager, SBOM, or container-image distribution.
- v1.0.0 is not yet published; source-level compatibility work must not be represented as a supported binary release.

## Important architecture facts

- Processing is local and deterministic; the CLI performs no network calls.
- The pipeline is parse → redact → normalize → match traces → match spans → diff → report.
- Wire-format parsing, domain comparison, reporting, and process exit behavior have separate package responsibilities.
- OTLP numeric kind/status enums are normalized to stable domain names; attribute values retain scalar, array, or key/value-list types in the parsed model.
- Generated trace/span IDs are removed only after in-trace parent relationships are converted to canonical local references; they never serve as cross-run behavioral identity.
- Absolute start clocks and parser input order are absent from normalized values; dense relative order, structural subtree digests, and sorted typed stable attributes provide deterministic ordering.
- Comparison findings are domain results, not Go errors; the CLI maps them to policy exit codes.
- All reporters consume one ordered comparison-result model.
- The Go API and MCP share the comparison pipeline in `internal/compare`. MCP uses normalized span matches to explain findings and reserves stdout for JSON-RPC frames.
- ADR 0003 freezes the 1.x semantic boundary while leaving human text/HTML presentation, diagnostic wording, and JSON whitespace evolvable.
- No database, web app, frontend framework, or external service is part of v1.
- ADR 0001 records the architectural rationale.
- ADR 0002 fixes a finite v0.1 boundary: realistic OTLP JSON, deterministic matching, added/removed/error/latency findings, early redaction, three report formats, a reusable Action and regressed example, useful unit/integration/race/fuzz coverage, versioned binaries, and a 45–60 second demonstration.

## Latest validation record

TD-037 published `v1.0.0` at `c0e0047` on 2026-12-09. GitHub CI and the hosted rehearsal passed for the exact commit before tagging. The publication run verified the annotated tag, tested the clean checkout, built all five targets, and re-verified the checksum manifest before publishing. Independent downloads verified all five binary checksums and version labels plus the license notice checksum. The published Windows binary reported `tracedelta v1.0.0` and passed a synthetic baseline self-comparison. [Release workflow](https://github.com/ArinF1/TraceDelta/actions/runs/48313650411)

TD-040 passed the Windows format, test, vet, and build gate and `go test -race -count=1 ./examples/rag` on Go 1.26.12. A real CLI replay confirmed identical answers, exit `0` for the control, and exit `1` with exactly one removed `rag.retrieve` span.

On 2026-12-09, the initial Windows check failed three existing API-tour tests because the restricted sandbox denied TCP loopback (`connectex: An attempt was made to access a socket in a way forbidden by its access permissions.`). The check ended with `go test failed with exit code 1.` The same check passed with loopback access.

The first Linux release rehearsal on Go 1.26.12 passed the essential, race, fuzz, generic CLI, Action entry-point, and five-target packaging checks. The dry run verified six SHA-256 entries for the five binaries and the added license notice file. Before the dependency update, `govulncheck` found an advisory at module level for `golang.org/x/sys` v0.41.0 and zero reachable vulnerabilities. The candidate now uses fixed v0.44.0. [Go advisory GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024)

After the dependency update, `go mod tidy`, `go mod verify`, and the repository-native `./scripts/check.ps1` passed with Go 1.26.12 on Windows. The native gate checked formatting, 11 test packages, vet, and the CLI build. Both changed shell scripts passed Bash syntax checks, and actionlint 1.7.12 passed on the release workflow.

A clean Linux clone of local candidate `96b4d3f` passed `make clean`, `bash ./scripts/check.sh`, `go test -race -count=1 ./...`, `bash ./scripts/fuzz-smoke.sh`, `go mod tidy -diff`, `go mod verify`, the generic CLI and Action entry-point smokes, `make run-example`, and `bash ./scripts/build-release.smoke.sh` with Go 1.26.12. `govulncheck` reported no findings on Windows and Linux after the dependency update. The candidate then incorporated the current GitHub `main` workflow pins and the same-name, different-kind MCP test. The targeted test, Windows native gate, and actionlint passed again after that integration. GitHub CI passed for `main` at `ea3a6f4`. [GitHub main CI](https://github.com/ArinF1/TraceDelta/actions/runs/46290124593)

Validated on 2026-11-29 through TD-039. The pre-change sandboxed Windows gate failed three existing API-tour tests with `connectex: An attempt was made to access a socket in a way forbidden by its access permissions.` and ended with `go test failed with exit code 1.` The final Windows gate with loopback access passed formatting, the full Go test suite, vet, and the CLI build. The full race suite, configured golangci-lint, and module verification passed.

MCP handler and in-memory tests verified typed discovery and fixture calls, attribute and diagnostic redaction, bounded stable results, and session recovery after invalid calls. A separate smoke exercised all three tools with the built executable and checked stdout framing. The shell essential, bounded fuzz, generic CI, Action-entry, and five-target release smokes passed. The first native watchdog test run reported `lock probe timed out after 5 second(s) (PID 35936); process-tree cleanup succeeded.` The standalone rerun passed.

Validated on 2026-07-29 through TD-036. The first pre-change Windows gate inside the restricted sandbox failed because the normal Go cache was inaccessible (`pattern ./...: open C:\Users\arinh\AppData\Local\go-build\...: Access is denied` followed by `go test failed with exit code 1.`); the required rerun with the normal shared cache passed formatting, all eleven pre-change packages, vet, and CLI build. The final repository-native Windows gate again passed formatting, all eleven packages, vet, and CLI build, and `go test -race -count=1 ./...` passed all eleven packages.

The final bounded fuzz smoke completed 12,203 parser, 2,163 matcher, and 308 reporter executions after their retained seed corpora without failure. Fresh real-binary generic-CLI and Action-entry smokes passed no-difference `0`, regression `1`, malformed/missing-input `2`, artifact-preservation, and partial-report cleanup behavior. The five-target release smoke built Linux amd64/arm64, macOS amd64/arm64, and Windows amd64, verified every checksum, found the exact version identity in every binary, executed the native `v1.0.0-test` artifact, refused an existing output directory, and rejected plain, leading-zero, dotted-suffix, and leading-zero-prerelease labels. The release workflow parsed as YAML, changed shell scripts parsed under Bash, the existing annotated v0.1.0 tag confirmed the tag-object/peeled-commit assumption, `go mod verify` passed, and `go doc -all ./pkg/tracedelta` exposed only the documented public-owned v1 types and literal constants.

Single-iteration synthetic benchmark smokes on Windows/amd64 with an Intel i7-1255U recorded 1,000-span parsing at 6.51 ms/4.31 MB, 10,000-span parsing at 66.52 ms/51.58 MB, a 1,024-span parent chain at 6.07 ms/5.59 MB, and 10,000 wide siblings at 56.69 ms/58.88 MB. These characterize the implemented envelope; they are not performance guarantees. Final independent code and release reviews found no remaining correctness, compatibility, or exact-`v1.0.0` publication blocker. No tag or release was created.

Validated on 2026-07-22 through TD-035. The public API tour's focused package tests passed deterministic OTLP generation, loopback route/method behavior, oversize-response rejection, all five expected findings, report/redaction contracts, and output-directory overwrite refusal. A live run created non-empty 3,573-byte baseline, 3,586-byte candidate, 456-byte text, 2,886-byte JSON, and 6,469-byte HTML artifacts; it reported one added, one removed, three changed spans, and five typed changes. The repository-native Windows entry point then passed formatting, all eleven packages, vet, and CLI build. `go test -race -count=1 ./...` passed all eleven packages, including the server example.

Validated on 2026-07-21 through TD-034. The repository-native Windows entry point passed formatting, all ten packages, vet, and CLI build after the final foundation workflow correction. PR #6 passed both Linux and Windows required checks and was squash-merged at `53b02a9`. Read-only release run `29867684415` built and verified all five targets while skipping publication. Tag run `29867939602` then built the same targets, verified checksums before and after artifact transfer, and published v0.1.0. An independent public download contained the exact five binaries plus checksum manifest; all five hashes matched and the Windows binary passed representative-fixture self-comparison with exit `0`.

The demonstration renderer completed its real-time acceptance run in 58.7 seconds and read finite WebM metadata of exactly 52 seconds. The published 4,309,214-byte asset has SHA-256 `e7cbb9841b58df4da9ae99c5763996a71078ca75071050041a0697307961af1b`, matching GitHub's asset digest. Visual inspection covered the terminal, HTML report, and failing-Action scenes. The source contains only synthetic operation names and public project references; no secret, personal, or production trace data is included.

After the demonstration and release-state documentation changes, the final repository-native Windows gate passed in 46.4 seconds: formatting was clean, all ten packages passed, vet returned no findings, and the CLI built. `go test -race -count=1 ./...` then passed all ten packages in 22.5 seconds. The PowerShell renderer parsed cleanly, its vendored source matched upstream 1.0.6 line-for-line, and source audits found no network/browser-storage code or sensitive-looking demo values.

PR #7 was replayed onto the rebased foundation as commit `8d6b247`, restoring its intended two-file, 12-addition/11-deletion, mergeable diff. Both refreshed Linux jobs and both Windows jobs passed; `compare-example` failed intentionally in 21 seconds. Fresh artifact `8510863623` contains the exact non-empty 390-byte text, 2,398-byte JSON, and 6,206-byte HTML reports, and the JSON/text checks confirmed one added, one removed, two changed, and the documented four findings.

After the demonstration and release-state documentation changes, the final repository-native Windows gate passed in 46.4 seconds: formatting was clean, all ten packages passed, vet returned no findings, and the CLI built. `go test -race -count=1 ./...` then passed all ten packages in 22.5 seconds. The PowerShell renderer parsed cleanly, its vendored source matched upstream 1.0.6 line-for-line, and source audits found no network/browser-storage code or sensitive-looking demo values.

The preceding TD-032 validation recorded 28,643 parser fuzz executions, 4,401 matcher executions, and 2,625 reporter executions. The Action entry smoke passed pass/regression/tool-error outcomes and text/JSON/HTML consistency; `go test -race -count=1 ./...` passed all ten packages. Foundation PR #6's Linux CI included bounded fuzz plus real composite-Action `0`/`1`/`2` checks.

The preceding comprehensive validation was recorded on 2026-07-19 after TD-029, using Go 1.26.0 and Windows PowerShell 5.1 on Windows:

```text
powershell.exe -Command 'go vet ./...'
powershell.exe -NoLogo -NoProfile -NonInteractive -ExecutionPolicy Bypass -File .\scripts\check.tests.ps1
powershell.exe -NoLogo -NoProfile -NonInteractive -ExecutionPolicy Bypass -File .\scripts\check.ps1
gofmt -l <all Go files>
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go mod verify
go build -trimpath -o <temporary binary> ./cmd/tracedelta
<temporary binary> compare --baseline testdata/baseline.json --candidate testdata/candidate.json
<temporary binary> compare --baseline testdata/otlp-representative.json --candidate testdata/otlp-representative.json
git diff --check
```

The pre-change `go test -count=1 ./...` baseline passed across all eight packages. Direct, nested PowerShell, and five concurrent warm-cache vet probes all exited `0` in approximately 0.4–4.0 seconds, with no surviving Go tool processes. A deliberately fresh disposable cache exceeded a separate 30-second diagnostic bound, confirming that repository validation should retain the normal shared Go cache.

The final focused Windows watchdog suite passed its duplicate-PATH application resolution, success, nonzero-exit, pre-assignment start-gate, timed-out parent/child-tree cleanup, path-with-spaces, and concurrent-lock probes. The pre-gate design passed an eight-run probe series and 800 rapid assignment attempts, but review correctly identified a theoretical start/assignment race; the final design prevents target execution until its launcher belongs to the Job Object and waits for the job's active-process count to reach zero. The bounded Windows entry point then passed from an unrelated working directory with the normal shared cache and removed its temporary CLI executable.

Final formatting covered all 15 Go files; all eight Go packages passed uncached normal and race-enabled suites; direct vet completed with no findings; the standard-library-only module graph verified; and the CLI built successfully. The compatibility comparison returned exactly `1` with the documented four findings, while representative-fixture self-comparison returned exactly `0`. The exact nested PowerShell vet command returned `0` in 1.6 seconds. Diff whitespace, merge-marker, TODO, high-confidence secret, temporary-artifact, and intended-status checks were clean.

The recurring `Script running with cell ID ...` status was the automation layer yielding after its observation window while the shell cell remained active. Resuming the same cell with the wait operation returned the command's real completion; the status was not a `go vet` hang. Repository automation must use the serial Windows entry point and treat its final mutex, timeout, cleanup, and process-exit messages as authoritative.

## Next recommended task

The stable release is published. Select post-v1 work from the [prioritized backlog](tasks.md).
