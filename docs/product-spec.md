# What TraceDelta compares

TraceDelta answers one question during code review. When you run the same scenario on two builds, which recorded operations changed?

The **baseline** is a reference run, usually from the target branch. The **candidate** is the run under review. You run the applications and capture both traces. TraceDelta compares the exports locally. A passing result only covers the operations you captured and the rules below.

## Comparison rules

| Finding | When it appears |
| --- | --- |
| Added span | An operation exists only in the candidate. |
| Removed span | An operation exists only in the baseline. |
| Status change | A matched span changes status, including a recovery from `ERROR`. |
| Error type change | Both spans have `ERROR` status and their string `error.type` evidence differs. Missing and empty values are distinct. |
| Duration increase | A matched span gets slower by at least the relative **and** absolute thresholds. Defaults are 20% and 10 ms. |

For example, increasing from 20 ms to 25 ms exceeds 20% but adds only 5 ms, so the default policy reports no slowdown. Increasing from 50 ms to 60 ms meets both thresholds exactly and produces a finding. See [threshold options](cli-spec.md#duration-threshold) for zero baselines and overrides.

TraceDelta [matches traces and spans](trace-matching.md) using operation names, service, kind, selected HTTP and RPC attributes, and parent context. It ignores regenerated IDs, absolute timestamps, and input array order. An ambiguous match stops the comparison. A change of parent alone produces no finding when the operation can still be paired.

## Inputs and privacy

Supply one OTLP/HTTP JSON request or a trace-only OTLP File Exporter JSONL stream per run. See the [supported input profile](../testdata/README.md) for accepted encodings and examples. Empty captures and inputs over the [resource limits](cli-spec.md#input-safety-envelope) fail comparison.

TraceDelta removes denied attributes before matching. Error messages and stack traces never appear as finding evidence. Use sanitized operation names and review [what can appear in reports](privacy-and-security.md) before sharing them.

## Results and compatibility

Text, [JSON](json-report-schema.md), and offline HTML report the same ordered findings. The CLI exits `0` for no findings, `1` for any finding, and `2` for an error. The [GitHub Action](github-action.md) exposes the result separately so workflows can upload reports before failing a job.

The [1.x compatibility policy](decisions/0003-v1-stability-boundary.md) covers the input profile, comparison rules, CLI, public Go API, Action, and JSON schema. New finding categories and evidence keys require explicit opt-in during 1.x.

TraceDelta does not collect telemetry, compare metrics or logs, analyze SQL predicates, or infer which source change caused a finding. See the [backlog](tasks.md) for proposed work.
