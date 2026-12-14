# GitHub Action

Use [the pull request workflow](../examples/github-action/compare.yml) to compare two trace files, upload the reports, then fail the job if TraceDelta finds differences. Supply both files on the runner before the comparison step. The example uses synthetic fixtures.

The Action builds the CLI from the source at the selected ref. Use a runner with Bash and Go 1.26. The following steps assume both files are already available.

```yaml
- uses: actions/setup-go@v6
  with:
    go-version: "1.26.x"

- id: tracedelta
  uses: ArinF1/TraceDelta@v1.0.0
  with:
    baseline: artifacts/baseline.json
    candidate: artifacts/candidate.json

- name: Fail on behavioral differences
  if: steps.tracedelta.outputs.exit-code == '1'
  run: exit 1
```

A comparison with findings succeeds as an Action step so you can upload the reports before enforcing the result. A tool error fails the step directly. The full workflow uses `continue-on-error` with an explicit final check to handle both outcomes.

For pull requests from forks, use `pull_request` with `contents: read`, disable persisted checkout credentials, and keep secrets out of the job. The Action needs no write access.

## Inputs

| Input | Required | Default | Meaning |
| --- | --- | --- | --- |
| `baseline` | Yes | none | Baseline OTLP JSON or trace-only File Exporter JSONL path. |
| `candidate` | Yes | none | Candidate OTLP JSON or trace-only File Exporter JSONL path. |
| `report-directory` | No | `tracedelta-reports` | New directory for selected reports; an existing path fails closed. |
| `duration-threshold` | No | `20%` | Minimum relative latency increase. |
| `duration-threshold-absolute` | No | `10ms` | Minimum absolute latency increase. |
| `redact-attributes` | No | empty | Newline-separated exact attribute keys added to built-in redaction. Blank lines are ignored. |

## Outputs and result handling

| Output | Values |
| --- | --- |
| `outcome` | `no_differences`, `differences`, or `error` |
| `exit-code` | `0`, `1`, or `2` |
| `report-directory` | Requested report-directory path. |
| `text-report` | Terminal text report path for a completed comparison. |
| `json-report` | JSON report path for completed comparisons. |
| `html-report` | Standalone HTML report path for completed comparisons. |

Upload reports only for exit codes `0` and `1`. Exit `2` leaves no reports. Empty captures and files exceeding the [CLI input limits](cli-spec.md#input-safety-envelope) produce this error.

Use synthetic or sanitized traces. Restrict artifact access, keep retention short, and avoid printing reports in job logs. See [privacy and security](privacy-and-security.md).
