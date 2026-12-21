# TraceDelta

[![CI](https://github.com/ArinF1/TraceDelta/actions/workflows/ci.yml/badge.svg)](https://github.com/ArinF1/TraceDelta/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ArinF1/TraceDelta)](https://github.com/ArinF1/TraceDelta/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

TraceDelta compares two OpenTelemetry trace exports and shows what changed at runtime. Run the same request on two builds to see which calls appeared, disappeared, failed, or slowed down.

[Download v1.0.0](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0) · [Watch the 52-second demo](https://github.com/ArinF1/TraceDelta/releases/download/v0.1.0/tracedelta-v0.1-demo.webm) · [CLI reference](docs/cli-spec.md) · [GitHub Action](docs/github-action.md)

## Try it locally

With Go 1.26 installed, run these commands from the repository root to compare two synthetic checkout requests.

```sh
go build ./cmd/tracedelta
./tracedelta compare --baseline testdata/baseline.json --candidate testdata/candidate.json
```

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

The example exits **1** because it found four differences. Compare `testdata/baseline.json` with itself to see a passing run.

## Install a release binary

Choose a [v1.0.0 binary](https://github.com/ArinF1/TraceDelta/releases/tag/v1.0.0) for Linux or macOS (amd64 or arm64) or Windows (amd64). Download the [license notices and checksum file](docs/release-process.md#release-artifacts) from the same release. Verify both the binary and the notices before use.

On Linux amd64, run the checksum command in the download directory. Confirm both files show `OK` before running the binary.

```sh
sha256sum --check tracedelta_1.0.0_checksums.txt --ignore-missing
chmod +x tracedelta_1.0.0_linux_amd64
./tracedelta_1.0.0_linux_amd64 --version
```

Place the verified binary on your `PATH` as `tracedelta` (`tracedelta.exe` on Windows).

## Compare your own traces

Capture the same scenario on the base branch and the proposed change. Save each run as [OTLP/HTTP JSON or trace-only JSONL](testdata/README.md). TraceDelta reads both files locally and [matches spans across runs](docs/trace-matching.md) even when IDs and timestamps change.

```sh
tracedelta compare --baseline base.json --candidate pr.json --format html --output report.html
```

Open `report.html` offline, or use `--format json` for the [versioned JSON report](docs/json-report-schema.md). All formats use the same exit codes.

| Exit | Meaning |
| --- | --- |
| `0` | No differences met the comparison rules. |
| `1` | The report contains one or more differences. |
| `2` | The comparison failed. Check stderr for input, matching, or output errors. |

By default, a slowdown must reach **both 20% and 10 ms**. You can [tune the thresholds](docs/cli-spec.md#duration-threshold) without affecting added or removed spans, status changes, or changes to `error.type` between error spans.

TraceDelta removes common sensitive attributes before matching. Span names and file paths can still appear in reports. [Review the privacy guidance](docs/privacy-and-security.md) before sharing them.

## Integrations and examples

| Goal | Guide |
| --- | --- |
| Check a pull request and keep the reports | [GitHub Actions workflow](examples/github-action/compare.yml) · [Other CI providers](examples/ci/README.md) |
| Inspect a regression with an MCP client | [Local MCP setup](docs/cli-spec.md#client-setup) |
| Compare traces from Go | [Public API tour](examples/api-tour/README.md) |
| Reproduce a failing pull request | [Checkout example](examples/regression-app/README.md) |
| Detect skipped retrieval despite an identical answer | [Offline RAG example](examples/rag/README.md) |
| Measure an HTTP slowdown with PostgreSQL | [MatterHarbor demo](examples/matterharbor/README.md) |

## Support

[Search issues](https://github.com/ArinF1/TraceDelta/issues) or [report a bug](https://github.com/ArinF1/TraceDelta/issues/new/choose). Include your TraceDelta version, OS, command, expected result and actual output. Use synthetic traces and remove private details. [Report vulnerabilities privately](.github/SECURITY.md).

[Changelog](CHANGELOG.md) · [Architecture](docs/architecture.md) · [Contributing](.github/CONTRIBUTING.md) · [Security](.github/SECURITY.md) · [MIT license](LICENSE)
