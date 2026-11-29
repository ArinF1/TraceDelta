# AGENTS.md

This file is the persistent working agreement for coding agents contributing to TraceDelta. The repository, not prior chat history, is the source of truth.

## Before making changes

1. Read, in order:
   - `README.md`
   - `docs/product-spec.md`
   - `docs/architecture.md`
   - `docs/current-state.md`
   - `docs/tasks.md`
   - any relevant ADRs in `docs/decisions/`
2. Run the existing tests before changing code. Record any pre-existing failure rather than hiding it in later results.
3. Select one clearly defined task. If it is not already in `docs/tasks.md`, add it before expanding the implementation.

## Working rules

- Work on one clearly defined task at a time.
- Do not silently expand project scope. Record useful follow-up work in `docs/tasks.md` instead.
- Add or update tests for every behavioral change.
- Update documentation whenever public behavior, commands, formats, or guarantees change.
- Record important architectural decisions as ADRs in `docs/decisions/`.
- Update `docs/current-state.md` after meaningful work.
- Update `docs/tasks.md` whenever tasks are completed, added, removed, or reprioritized.
- Append a brief entry to `docs/session-log.md` at the end of every work session. Do not rewrite old entries except to correct an objective factual error.
- Never commit secrets, credentials, personal data, or raw production traces. Test traces must be synthetic and safe to publish.
- Preserve backward compatibility unless a documented decision explicitly permits a break.
- Prefer simple, testable code and standard-library solutions over premature abstractions.
- Do not claim a feature is complete unless tests demonstrate its required behavior.
- Do not add a `TODO` comment without a corresponding TraceDelta task ID, for example `TODO(TD-014)`.
- Leave the repository buildable and testable.

## Architecture and invariants

- `cmd/tracedelta` owns command dispatch, standard streams, and process exit codes. `pkg/tracedelta` owns the public Go API and report writers.
- `internal/compare` runs the shared pipeline. `internal/otlp` parses into `internal/model`, then `internal/redact` removes denied attributes before `internal/normalize` builds evidence. `internal/match` pairs traces and spans, `internal/diff` applies comparison policy, and `internal/report` renders ordered findings.
- `internal/mcp` owns SDK transport wiring, tool schemas, and tool projections. Keep the comparison rules in the core packages. MCP responses use normalized redacted evidence with an additional restricted output projection.
- Preserve deterministic pairing, finding order, and byte-stable MCP tool payloads. Generated IDs and absolute clocks cannot determine cross-run identity. Return explicit errors for ambiguous matches.
- Keep `tracedelta mcp` stdout exclusive to JSON-RPC frames. Route process diagnostics to stderr and return recoverable tool failures as MCP tool errors.

## Build and test commands

```bash
go build ./cmd/tracedelta
go test ./...
go vet ./...
go test -race ./...
golangci-lint run
```

`go vet` is the CI static-analysis check. `golangci-lint run` applies the repository's `.golangci.yml` when golangci-lint is installed. Run `make check` or `./scripts/check.sh` for the Unix essential gate. The race detector requires CGO and a supported C compiler.

Cover behavioral changes at the relevant package and public entry point. Use synthetic traces in `testdata/` or test-local fixtures. For MCP changes, test handler behavior, schema discovery and calls over SDK in-memory transports, privacy in both structured and text results, stable ordering, and stdio purity when changing command wiring.

## Windows validation

- Use `.\scripts\check.ps1` as the repository-native Windows formatting, test, vet, and build entry point. Run `scripts/check.tests.ps1` after changing its watchdog behavior.
- Let the script run Go checks serially with the normal shared Go cache; do not place required Go validation commands in a parallel command batch or replace `GOCACHE` with a disposable cache.
- The script's repository mutex and per-command watchdog are validation failures when they trigger; report their final messages exactly.
- If an automation client returns a still-running command-cell identifier after its polling window, resume that same cell with the client's wait operation. The yield itself is not evidence that the displayed child command is hung.

## Required end-of-session checklist

Before ending a session, complete every applicable item:

- [ ] The selected task's acceptance criteria have been checked.
- [ ] Tests were added or updated for behavioral changes.
- [ ] `gofmt` was run on changed Go files.
- [ ] `go test ./...` passes.
- [ ] `go vet ./...` passes.
- [ ] The CLI builds when executable code changed.
- [ ] Relevant user-facing documentation is accurate.
- [ ] Architectural decisions were recorded as ADRs when warranted.
- [ ] `docs/current-state.md` reflects the repository now.
- [ ] `docs/tasks.md` reflects completed and newly discovered work.
- [ ] A brief entry was appended to `docs/session-log.md`.
- [ ] The diff contains no secrets, personal data, production traces, or accidental generated files.
- [ ] `git status` contains only intended changes.

If a check cannot be completed, document the exact reason in `docs/current-state.md` and the session log. Never represent an unrun check as passing.
