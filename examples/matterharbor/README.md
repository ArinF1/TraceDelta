# MatterHarbor latency demo

**On GitHub:** Once the workflow is on the default branch, open **Actions → MatterHarbor latency demo → Run workflow**. Download `matterharbor-reports` from the run summary and open the slowed comparison’s HTML report. The control should have zero findings. The delayed run should have one duration finding for `MatterHarbor.Api`’s `GET /api/cases/` span.

The demo starts the [pinned MatterHarbor API](https://github.com/ArinF1/MatterHarbor/blob/688f3afadffffae4baa9c31738a5e1dd2d7c247e/src/MatterHarbor.Api/Program.cs#L186-L195) in Development with a disposable loopback PostgreSQL cluster. Its fictional Alex persona lists one seeded streetlight repair case. Three fresh API processes serve that same request. Only the last build has the [one-second handler delay](delay.patch).

Each process warms the route three times. A sampled W3C trace parent selects the measured request. MatterHarbor’s OpenTelemetry SDK sends real spans over OTLP/gRPC to a local Collector, whose file exporter writes trace-only JSONL. Capture checks the request’s trace ID, server span, and PostgreSQL child. The [workflow](../../.github/workflows/matterharbor-demo.yml) uses the v0.1.0 Action with both a 50% and a 250 ms latency threshold to tolerate runner jitter.

The workflow uploads the two HTML and two JSON reports for three days before enforcing the result. **Exit 1 at the final gate is the intended demonstration.** A failed capture, Action error, missing report, unexpected control result, or wrong finding is a demo failure (exit 2). Raw exports and service logs stay in the scratch directory. The workflow needs no Azure resources or repository secrets.

## Local replay

From the repository root, use Bash with Git, Python 3, .NET SDK 10.0.300, PostgreSQL server tools (`initdb` and `pg_ctl`), [Collector core 0.145.0](https://github.com/open-telemetry/opentelemetry-collector-releases/releases/tag/v0.145.0) (`otelcol`), and the [TraceDelta v0.1.0 binary](https://github.com/ArinF1/TraceDelta/releases/tag/v0.1.0) named `tracedelta` on PATH. Run as a regular user with loopback ports 14317, 15080 and 15432 free.

```bash
demo=tmp/matterharbor   # choose a fresh directory for each replay
python3 examples/matterharbor/capture.py "$demo" || exit 2
codes=()
for run in control slowed; do
  code=0
  bash scripts/ci-compare.sh "$(command -v tracedelta)" "$demo/baseline/capture.jsonl" \
    "$demo/$run/capture.jsonl" "$demo/$run/tracedelta-reports" \
    --duration-threshold 50% --duration-threshold-absolute 250ms || code=$?
  codes+=("$code")
done
python3 examples/matterharbor/gate.py "$demo" "${codes[@]}"
```

The control exits 0 and the slowed comparison exits 1. Open `$demo/slowed/tracedelta-reports/tracedelta-report.html` to inspect the measured durations.
