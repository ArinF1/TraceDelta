package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ArinF1/TraceDelta/pkg/tracedelta"
)

func TestRetrieveAndGenerate(t *testing.T) {
	if got := retrieve(question); got != kioskAnswer {
		t.Fatalf("retrieve kiosk question = %q, want %q", got, kioskAnswer)
	}
	if got := generate(retrieve("Can I RENEW my loan?")); got != renewalAnswer {
		t.Fatalf("generate renewal response = %q, want %q", got, renewalAnswer)
	}
	if got := retrieve("parking"); got != "" {
		t.Fatalf("unmatched query returned %q", got)
	}
}

func TestSkippedRetrievalIsTheOnlyFinding(t *testing.T) {
	dir := t.TempDir()
	baseline, candidate := filepath.Join(dir, "baseline.json"), filepath.Join(dir, "candidate.json")
	var baselineAnswer, candidateAnswer bytes.Buffer
	if err := run([]string{"--output", baseline}, &baselineAnswer, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--scenario", "skip-retrieval", "--output", candidate}, &candidateAnswer, io.Discard); err != nil {
		t.Fatal(err)
	}
	if baselineAnswer.String() != kioskAnswer+"\n" || baselineAnswer.String() != candidateAnswer.String() {
		t.Fatalf("answers differ or are unexpected: baseline %q, candidate %q", &baselineAnswer, &candidateAnswer)
	}

	for _, path := range []string{baseline, candidate} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, content := range []string{question, kioskAnswer, renewalAnswer} {
			if strings.Contains(string(data), content) {
				t.Fatalf("trace %s contains pipeline content", filepath.Base(path))
			}
		}
	}

	control, err := tracedelta.CompareFiles(baseline, baseline, tracedelta.DefaultOptions())
	if err != nil || control.HasDifferences() {
		t.Fatalf("self-comparison = %+v, error %v", control, err)
	}
	comparison, err := tracedelta.CompareFiles(baseline, candidate, tracedelta.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.Changes) != 1 || comparison.Changes[0].Kind != tracedelta.ChangeKindRemoved ||
		comparison.Changes[0].SpanName != "rag.retrieve" {
		t.Fatalf("changes = %+v, want only removed rag.retrieve", comparison.Changes)
	}

	repeat := filepath.Join(dir, "repeat.json")
	if err := run([]string{"--output", repeat}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(baseline)
	if err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--output", baseline}, io.Discard, io.Discard); err == nil {
		t.Fatal("rerun unexpectedly replaced the existing trace")
	}
	replayed, err := os.ReadFile(repeat)
	if err != nil {
		t.Fatal(err)
	}
	preserved, err := os.ReadFile(baseline)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, replayed) || !bytes.Equal(first, preserved) {
		t.Fatal("baseline trace was nondeterministic or replaced")
	}
}
