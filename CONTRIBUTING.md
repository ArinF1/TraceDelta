# Contributing to TraceDelta

Start with an [open issue](https://github.com/ArinF1/TraceDelta/issues) or the [backlog](docs/tasks.md). For a larger proposal, describe the trace comparison you need and the result you expect before starting implementation. [Report vulnerabilities privately](SECURITY.md).

## Run the checks

Clone the repository and install Go 1.26.

```sh
git clone https://github.com/ArinF1/TraceDelta.git
cd TraceDelta
```

| Platform | Command |
| --- | --- |
| Linux or macOS with Bash | `make check` or `./scripts/check.sh` |
| Windows PowerShell | `.\scripts\check.ps1` |

Run the checks before and after your change. They verify formatting, run the Go tests and `go vet`, and build the CLI. See the [development guide](docs/development.md) for race tests, fuzzing, benchmarks, and examples.

## Prepare a pull request

1. Create a branch from `main` and keep the change focused on one issue.
2. Add tests for changed behavior. Use synthetic traces and check the order of findings. Keep credentials, personal data, production traces, and generated reports out of Git.
3. Update the relevant guides and the [changelog](CHANGELOG.md) for user-visible changes. Check the [1.x compatibility policy](docs/decisions/0003-v1-stability-boundary.md) and document significant design decisions in an [ADR](docs/decisions/).
4. Follow the [repository checklist](AGENTS.md#required-end-of-session-checklist). Link the issue or task in your pull request, summarize the impact, and include the checks you ran.

See the [product specification](docs/product-spec.md) for the comparison rules and the [architecture guide](docs/architecture.md) for package responsibilities.

Participation follows the [code of conduct](CODE_OF_CONDUCT.md). Contributions are licensed under the [MIT License](LICENSE).
