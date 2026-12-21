# Deliberately regressed example application

This tiny Go program writes a deterministic synthetic OTLP/HTTP JSON trace. It makes no network call, uses no environment secret, and contains no production data. The baseline scenario contains one checkout root span plus payment and cache child spans.

Generate an artifact from the current source:

```bash
mkdir -p artifacts
go run ./examples/regression-app --output artifacts/trace.json
```

The repository's `example-regression.yml` workflow checks out the pull request's base and candidate commits into separate directories, runs this command against each, and compares the two generated artifacts through the Action from the trusted base commit. Completed comparisons upload terminal text, JSON, and standalone HTML reports before the final policy gate.

Public draft [PR #7](https://github.com/ArinF1/TraceDelta/pull/7) intentionally changes only `scenario.go` and its contract test:

- `cache.get` is removed;
- `inventory.reserve` is added;
- `checkout.handle` changes from `OK` to `ERROR`; and
- `payment.charge` grows from 40ms to 70ms, exceeding both default thresholds.

The pull request is expected to fail with exactly those four behavioral findings. The base artifact is always regenerated from `github.event.pull_request.base.sha`, so maintainers can close/reopen or recreate the branch without rewriting history or storing generated trace files in Git.

## Video

[Watch the 52-second TraceDelta v0.1 demonstration](https://github.com/ArinF1/TraceDelta/releases/download/v0.1.0/tracedelta-v0.1-demo.webm).

## Reproduce the comparison

The two commits used in the demo regenerate both trace exports rather than storing generated traces in Git. From a clone with Go 1.26 and Bash:

```bash
git fetch origin d985aff31dde3e01eafddfa0438109ef52100558 8d6b247c23a6b978943d88ca7f51cf458cc9e912

demo_root="$(mktemp -d)"
git worktree add --detach "${demo_root}/baseline-source" d985aff31dde3e01eafddfa0438109ef52100558
git worktree add --detach "${demo_root}/candidate-source" 8d6b247c23a6b978943d88ca7f51cf458cc9e912

(cd "${demo_root}/baseline-source" && \
  go run ./examples/regression-app --output "${demo_root}/baseline.json")
(cd "${demo_root}/candidate-source" && \
  go run ./examples/regression-app --output "${demo_root}/candidate.json")
(cd "${demo_root}/baseline-source" && \
  go build -trimpath -o "${demo_root}/tracedelta" ./cmd/tracedelta)

set +e
bash "${demo_root}/baseline-source/scripts/ci-compare.sh" \
  "${demo_root}/tracedelta" \
  "${demo_root}/baseline.json" \
  "${demo_root}/candidate.json" \
  "${demo_root}/reports" >"${demo_root}/tracedelta-report.txt"
status=$?
set -e
test "${status}" -eq 1

ls -l "${demo_root}/tracedelta-report.txt" "${demo_root}/reports/"*
```

The expected findings are `ADDED inventory.reserve`, `REMOVED cache.get`, `checkout.handle OK -> ERROR`, and `payment.charge 40ms -> 70ms` under the default `20%` and `10ms` thresholds.

## Recording source

The [v1.0.0 source archive](https://github.com/ArinF1/TraceDelta/archive/refs/tags/v1.0.0.zip) preserves the [recording script](https://github.com/ArinF1/TraceDelta/blob/v1.0.0/scripts/record-demo.ps1), [HTML source, WebM helper, and license](https://github.com/ArinF1/TraceDelta/tree/v1.0.0/docs/demo). To recreate the video on Windows with Microsoft Edge, extract that archive and run the following from its root.

```powershell
.\scripts\record-demo.ps1 -OutputDirectory C:\tmp\tracedelta-demo
```
