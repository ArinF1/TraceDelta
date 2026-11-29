# ADR 0004 — Local MCP tools

## Status

Accepted

## Context

Coding agents need structured comparison and inspection and a way to check the same policy as CI. The public Go API exposes ordered findings, while inspection also needs the normalized matched spans and their evidence. Trace attributes and parser diagnostics can carry private data into model context.

## Decision

- Use the official Go MCP SDK over local stdio. The client launches `tracedelta mcp` and supplies paths to regular files. Keep stdout exclusive to protocol frames.
- Share the pipeline through `internal/compare`. The public API and CLI use the same finding rules and public result types. MCP builds its own bounded projections from the same findings and normalized matches.
- Expose typed, read-only comparison, inspection, and gate tools. Assign local regression IDs in comparison order. Use the existing thresholds and gate policy. Apply finite byte, span, and parent-depth limits to MCP inputs, and reject empty captures.
- Always apply existing redaction before matching. Users can extend the denylist with a small JSON file. MCP additionally masks free-form attribute values and omits raw parser diagnostics. Span operation names remain visible for linking findings to code, so the inputs should use sanitized operation labels.

## Consequences

The official SDK is a new Go module dependency. Agents can use the same comparison semantics as CI while receiving a bounded subset of evidence. Launch the server with a trusted client since the client can request files accessible to the process. The MCP entry point adds a local interface without adding a hosted service.

## Alternatives considered

- Invoking the CLI and parsing its report would add process overhead and discard normalized match evidence that inspection needs.
- Returning the full CLI report or raw normalized matches would expose more trace-derived data than agent workflows require.
