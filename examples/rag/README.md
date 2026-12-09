# RAG retrieval regression example

The demo answers a fictional library help question through lexical retrieval over two documents and a deterministic generation stub. Without retrieved context, the stub returns a canned answer that happens to match the grounded one. Comparing the traces reveals that the candidate skipped retrieval even though both runs print the same answer.

Run from the repository root in PowerShell using a new output directory.

```powershell
New-Item -ItemType Directory -Path tmp/rag
go build -o tmp/rag/tracedelta.exe ./cmd/tracedelta
go run ./examples/rag --scenario baseline --output tmp/rag/baseline.json
go run ./examples/rag --scenario skip-retrieval --output tmp/rag/candidate.json

.\tmp\rag\tracedelta.exe compare --baseline tmp/rag/baseline.json --candidate tmp/rag/baseline.json
.\tmp\rag\tracedelta.exe compare --baseline tmp/rag/baseline.json --candidate tmp/rag/candidate.json
```

In Bash, create the directory with `mkdir -p tmp/rag` and invoke the binary as `./tmp/rag/tracedelta.exe` if you use the same build path.

The self-comparison exits `0`. The candidate comparison exits `1` with exactly one finding.

```text
REMOVED  rag.retrieve
```

The example runs offline and uses synthetic span timings. Its OTLP JSON contains only the span names, IDs, parent relationships, and timings. The question, excerpts, and answer stay out of the traces. Each run requires a fresh output filename.
