// Package mcp exposes TraceDelta's local comparison pipeline to MCP clients.
package mcp

import (
	"context"
	"io"
	"log/slog"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Run serves MCP on the process's stdin and stdout until the client disconnects.
func Run(ctx context.Context, version string, stderr io.Writer) error {
	return newServer(version, stderr).Run(ctx, &sdk.StdioTransport{MaxLineLength: 64 << 10})
}

func newServer(version string, stderr io.Writer) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "tracedelta", Version: version}, &sdk.ServerOptions{
		Logger: slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
	})
	sdk.AddTool(server, readOnlyTool("compare_traces",
		"Compare two local OTLP JSON or JSONL trace files. Get finding counts, new and resolved errors, and the top latency regressions with IDs for inspect_regression."), compareTraces)
	sdk.AddTool(server, readOnlyTool("inspect_regression",
		"Inspect one changed span using its regression ID from compare_traces or check_gate, or an exact, unique operation name. Use the same files and options as the original comparison."), inspectRegression)
	sdk.AddTool(server, readOnlyTool("check_gate",
		"Check the same pass/fail policy as the TraceDelta CLI before opening a pull request. Get the verdict, total blocking findings, and up to 10 violations."), checkGate)
	return server
}

func readOnlyTool(name, description string) *sdk.Tool {
	return &sdk.Tool{
		Name: name, Description: description,
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}
}
