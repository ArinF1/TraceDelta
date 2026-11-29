package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPCommandArguments(t *testing.T) {
	for _, tt := range []struct {
		arg  string
		code int
		want string
	}{
		{"--help", exitNoDifferences, "Usage: tracedelta mcp"},
		{"unexpected", exitUsageError, "mcp does not accept arguments"},
	} {
		var stdout, stderr strings.Builder
		code := run([]string{"mcp", tt.arg}, &stdout, &stderr)
		if code != tt.code || stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.want) {
			t.Fatalf("run(mcp %s) = %d, stdout %q, stderr %q", tt.arg, code, stdout.String(), stderr.String())
		}
	}
}

func TestMCPCommandStdio(t *testing.T) {
	const childEnv = "TRACEDELTA_TEST_MCP_STDIO_CHILD"
	if os.Getenv(childEnv) == "1" {
		os.Exit(run([]string{"mcp"}, os.Stdout, os.Stderr))
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, executable, "-test.run=^TestMCPCommandStdio$")
	cmd.Env = append(os.Environ(), childEnv+"=1")
	cmd.Stderr = &stderr
	client := sdk.NewClient(&sdk.Implementation{Name: "tracedelta-stdio-test", Version: "test"}, nil)
	session, err := client.Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	path := fixturePath(t, "baseline.json")
	result, err := session.CallTool(ctx, &sdk.CallToolParams{
		Name: "check_gate", Arguments: map[string]string{"baseline_path": path, "candidate_path": path},
	})
	if err != nil || result.IsError || result.StructuredContent == nil {
		t.Fatalf("check_gate over stdio returned %+v, %v", result, err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("valid MCP exchange wrote unexpected diagnostics: %s", stderr.String())
	}
}
