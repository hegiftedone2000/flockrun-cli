package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestRunReturnsChildExitCode(t *testing.T) {
	cfg := config{
		lockPath: filepath.Join(t.TempDir(), "run.lock"),
		command:  []string{"sh", "-c", "exit 7"},
		quiet:    true,
	}
	var stdout, stderr bytes.Buffer
	if code := run(cfg, &stdout, &stderr); code != 7 {
		t.Fatalf("exit code = %d, want 7; stderr = %s", code, stderr.String())
	}
}
