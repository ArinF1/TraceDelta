# Release process

TraceDelta v0.1.0 was published on 2026-07-21 and remains the latest release while the v1 candidate is reviewed. The release workflow performs a read-only five-target dry run when manually dispatched and publishes only for pushed `v*` tags. Before packaging, the exact checkout must pass essential, race, fuzz, generic-CLI, and Action-entry validation. Its build job has `contents: read`; only the tag-gated publish job receives `contents: write`.

Each release run resolves the latest Go 1.26 patch before validation and packaging so it picks up toolchain and standard library security fixes.

## Release artifacts

For `v0.1.0`, the workflow produces exactly:

```text
tracedelta_0.1.0_linux_amd64
tracedelta_0.1.0_linux_arm64
tracedelta_0.1.0_darwin_amd64
tracedelta_0.1.0_darwin_arm64
tracedelta_0.1.0_windows_amd64.exe
tracedelta_0.1.0_checksums.txt
```

All binaries are `CGO_ENABLED=0`, trimmed-path Go builds from the tagged source. The checksum file uses SHA-256 and relative artifact names. The workflow verifies checksums before upload and again after the tag job downloads the build artifact. v0.1 does not promise signing, package-manager publication, an SBOM, or a container image.

The release also carries `tracedelta-v0.1-demo.webm`, a separately generated 52-second demonstration. Its transcript, SHA-256 digest, provenance, and reproduction steps are recorded in [`demo.md`](demo.md). The binary checksum manifest deliberately covers only the five executable artifacts.

The v1 bundle keeps the same five operating-system/architecture targets and naming pattern with `1.0.0` substituted for `0.1.0`. It also includes `tracedelta_1.0.0_licenses.txt`, which contains the TraceDelta, Go toolchain, and dependency license notices. The SHA-256 manifest covers the five binaries and the notice file. Every binary embeds the full requested label. The release smoke reads that linker identity from all five cross-built artifacts and executes the native artifact through `tracedelta --version`. A `v1.0.0-test` dry run reports `tracedelta v1.0.0-test`.

Run the exact five-target build locally with `make test-release-smoke`, or manually dispatch `.github/workflows/release.yml` with a non-release label such as `v1.0.0-test`. A manual dispatch uploads a short-lived workflow artifact and never enters the publish job.

## Versioning

The repository uses Semantic Versioning tags. The current published line is `v0.1.0`; ADR 0003 defines the compatibility promise that begins with the future `v1.0.0` tag:

- the documented input, CLI, Action, JSON, and public Go semantics remain backward compatible throughout 1.x;
- new default findings or evidence keys are opt-in because they can change CI outcomes;
- patch versions contain backward-compatible fixes, including documented security hardening; and
- prerelease identifiers may be used while candidate contracts are being validated; pushed prerelease tags are marked as prereleases on GitHub.

Human text/HTML presentation, diagnostic prose, and JSON whitespace are not byte-stable contracts. Any deliberate semantic CLI, Action, JSON schema, or public Go API break requires a new major version, changelog documentation, and normally an ADR.

## Release readiness

A release candidate must satisfy all of the following:

1. The target scope and acceptance criteria are complete in `docs/tasks.md`.
2. `docs/current-state.md` accurately describes the candidate, including limitations.
3. `CHANGELOG.md` contains all user-visible changes and no unreleased claims are missing.
4. CLI flags, output formats, exit codes, schemas, and compatibility notes are documented.
5. Public Go symbols are visible through `go doc`, external-consumer tests pass, and the input safety envelope is documented.
6. Empty, over-limit, malformed, and short-write paths fail closed without trace-value leakage or successful partial reports.
7. Development/release version output and the release bundle's embedded label are verified.
8. Test fixtures are synthetic and the diff has been reviewed for secrets/personal data.
9. Repository URLs, the Go module path, the security contact, and `CODEOWNERS` are canonical; no publication placeholders remain.
10. Dependency vulnerabilities and licenses have been reviewed, and the bundle includes the license notices and their checksum entry.
11. The complete verification suite passes from a clean checkout and leaves it unchanged before packaging.

## Verification commands

Run at minimum:

```bash
make clean
make check
make test-race
bash ./scripts/fuzz-smoke.sh

build_dir="$(mktemp -d)"
go build -trimpath -o "${build_dir}/tracedelta" ./cmd/tracedelta
bash ./scripts/ci-compare.smoke.sh "${build_dir}/tracedelta"
bash ./scripts/run-action.smoke.sh "${build_dir}/tracedelta"
```

Expected outcomes:

| Gate | Required result |
| --- | --- |
| Essential suite | Formatting, all packages, vet, and CLI build pass. |
| Race suite | Every package passes under `-race`. |
| Fuzz smoke | Parser, matcher determinism, and reporter escaping each complete their bounded fuzz interval without a crash or invariant failure. |
| Generic CLI smoke | Pass returns `0` with JSON/HTML reports, regression returns `1` with reports, invalid/missing input returns `2` without reports. |
| Action entry smoke | Pass and regression complete with mutually consistent text/JSON/HTML reports and structured outputs; missing input returns/fails with `2` and no report. |
| Composite Action CI | Local Action invocations prove pass `0`, regression `1`, and failing tool/input `2` behavior through GitHub's actual composite-step/output semantics. |
| Deliberate example | Normal repository jobs pass; `compare-example` fails on the four documented findings after uploading all three reports. |
| Version identity | Development builds report `dev`; the native release artifact reports the exact requested label. |

Then run the documented example and confirm its output and exit code with a built binary. For a report-format release, inspect every generated artifact and run format-specific escaping/schema tests.

Record exact commands, toolchain version, and outcomes in `docs/current-state.md` and append a session-log entry. An unrun check must never be recorded as passing.

## Release steps

1. Choose the version from demonstrated compatibility and scope.
2. Move relevant `CHANGELOG.md` entries from **Unreleased** into a dated version section.
3. Update version references and project state.
4. Re-run readiness and verification from the exact release commit; the workflow rejects a changed worktree before packaging.
5. Have another maintainer review the changelog, security contact, generated artifacts, and tag target when a second maintainer is available; until then, record the single-maintainer review limitation.
6. Create an annotated Git tag named `vX.Y.Z` from the reviewed commit. The workflow verifies its peeled commit against the tested checkout and rechecks the remote target immediately before publication.
7. Push the tag and let the reviewed release workflow create generated GitHub release notes; review those notes against the canonical changelog before treating publication as complete.
8. Download every published binary and the license notice file, then verify all six against the published SHA-256 checksums.
9. Run `--version` on the native published artifact and inspect every binary's embedded label during bundle verification.
10. Update `SECURITY.md` and current-state documentation to mark v1 supported only after the release and artifacts are real.
11. Restore an empty **Unreleased** section and update the development version on the next change.

Do not publish binaries from an unreviewed developer workstation workflow and do not add credentials to the repository to automate these steps. The tag workflow uses only GitHub's scoped job token and immutable commit pins for official actions.

## Rollback and corrections

Git tags and published artifacts should be treated as immutable. If a release is defective, document the problem, mark the release appropriately on the hosting platform, and issue a corrected version. Do not silently replace an artifact under an existing version. If a credential or personal data is exposed, follow the incident and history-removal guidance in [`privacy-and-security.md`](privacy-and-security.md) and [`../SECURITY.md`](../SECURITY.md).
