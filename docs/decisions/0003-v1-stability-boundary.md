# ADR 0003: Finite v1.0 stability boundary

## Status

Accepted

## Context

TraceDelta v0.1.0 already proves the complete local and pull-request workflow: it accepts a documented OTLP JSON profile, normalizes and matches deterministically, reports a deliberately small regression set in three formats, protects evidence with early redaction, and ships as a reusable Action plus checksum-verified binaries. Adding more analyzers would make v1 larger without making that proven workflow more dependable.

A v1 promise does require the existing product boundary to be supportable and safe to automate. Before this decision, the Go result types were aliases to an internal package and were not self-documenting, input streams and span graphs had no finite work envelope beyond recursive attribute depth, empty captures could pass as equal, report writers did not detect a short write with no accompanying error, release binaries could not identify their version, and tag publication did not re-run the full candidate checks on the tagged checkout.

## Decision

TraceDelta v1.0 will stabilize the existing v0.1 comparison product rather than add comparison categories.

The following behavior forms the 1.x compatibility boundary:

1. The documented OTLP/HTTP JSON request object and trace-only OTLP File Exporter JSONL profile, including the existing symbolic-enum compatibility fixtures.
2. Deterministic normalization, trace/span matching, finding order, built-in redaction, and caller-supplied narrowing through additional denied attribute keys.
3. The default finding set: added spans, removed spans, status changes, safe string `error.type` changes, and candidate duration increases meeting both the `20%` and `10ms` defaults.
4. The documented `compare` flags and overwrite policy, the `version`/`--version` identity paths, and exit codes `0`, `1`, and `2`.
5. The semantic fields and meanings of `tracedelta.report/v1`.
6. The public `pkg/tracedelta` options, limits, comparison/change types, constants, methods, and report writers documented by the package.
7. The reusable Action's documented inputs, outputs, and distinction between comparison exit `1` and tool/input exit `2`.

Each input uses a finite default safety envelope: 32 MiB of encoded data, 10,000 aggregate spans, 64 nested OTLP `AnyValue` levels, and 1,024 parent links in one trace. Go callers may set positive byte, span, and parent-depth overrides; zero selects the defaults and negative values fail before input is read. The CLI deliberately uses the defaults without adding limit flags. A successfully parsed input containing no spans is an error, because missing capture data must not silently pass a CI comparison.

Within 1.x, broader accepted input is additive. New finding categories, new default evidence keys, or a changed default policy must be opt-in unless a new major release is made, because they can turn an existing passing comparison into exit `1`. Security fixes may strengthen built-in redaction or default resource bounds when necessary, but must be documented and retain an explicit safe override where doing so would not preserve a vulnerability.

Compatibility does not promise byte-identical terminal text, JSON whitespace, diagnostic wording, HTML markup, or CSS. JSON field names/types/meanings, semantic finding content and order, escaping, result policy, and exit behavior are stable. The JSON `occurrence` field is deterministic within a comparison; it is not a durable identifier across unrelated reports.

Release binaries embed the full requested version label and expose it through `tracedelta version` and `tracedelta --version`; development builds report `dev`. The release smoke inspects all five cross-built artifacts for that linker identity and executes the native binary. The tag workflow requires an annotated tag whose peeled commit is the tested checkout, validates that checkout with the essential, race, fuzz, generic-CLI, and Action-entry gates, rejects validation-created worktree changes before packaging, and rechecks the remote tag target before publication.

The source may describe itself as a v1 candidate while v0.1.0 remains the latest published release. Supported-version tables and statements that v1 is published change only in the reviewed release commit covered by the separate publication task.

## Consequences

Positive consequences:

- v1 communicates compatibility and operational maturity instead of feature count.
- Existing v0.1 users retain their input, findings, report schema, Action, and CLI behavior.
- Broken or oversized capture jobs fail explicitly before producing a passing report.
- Go consumers receive a documented public domain surface without depending on internal package names.
- Published artifacts can be identified and cannot bypass validation of their exact source.
- Future analyzers can be evaluated from user evidence and introduced opt-in without destabilizing existing CI.

Costs and limitations:

- Empty trace envelopes that previously compared as equal now fail, which is an intentional pre-v1 correction.
- Inputs outside the default safety envelope require a typed Go override or preprocessing; the CLI stays finite.
- Human-oriented report presentation and error prose can evolve, so consumers must use the JSON schema rather than scrape text or HTML.
- v1 still does not compare database statement shapes, general relationship changes, metrics, or logs.

## Alternatives considered

- **Add database and relationship rules before v1:** Rejected because the current workflow is already useful, while new default rules would expand privacy and compatibility obligations.
- **Call v0.1 unchanged v1:** Rejected because hidden internal Go types, fail-open empty captures, unbounded work, unidentified artifacts, and tag-only build checks are not a credible stable boundary.
- **Create `tracedelta.report/v2`:** Rejected because product version and report-schema version solve different problems; the existing report schema already has an additive v1 policy.
- **Add CLI flags for every resource bound:** Rejected as unnecessary surface for the normal test-trace workflow. Typed Go overrides cover exceptional embedding needs without growing the stable CLI.
- **Add signing, package managers, containers, a web service, or a plugin runtime:** Deferred. None is necessary to stabilize the proven local comparator.
