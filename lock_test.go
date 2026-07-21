package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	cfg, err := parseArgs([]string{"-timeout", "2s", "/tmp/job.lock", "--", "echo", "hi"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if cfg.lockPath != "/tmp/job.lock" {
		t.Fatalf("lock path = %q", cfg.lockPath)
	}
	if cfg.timeout != 2*time.Second {
		t.Fatalf("timeout = %s", cfg.timeout)
	}
	if strings.Join(cfg.command, " ") != "echo hi" {
		t.Fatalf("command = %v", cfg.command)
	}
}

func TestParseArgsRejectsMissingSeparator(t *testing.T) {
	if _, err := parseArgs([]string{"/tmp/job.lock", "echo"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestAcquireLockTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	first, err := AcquireLock(path, 0)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	defer first.Release()

	start := time.Now()
	if _, err := AcquireLock(path, 80*time.Millisecond); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("second lock error = %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("timeout took too long: %s", elapsed)
	}
}

func TestReleaseAllowsReacquire(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	lock, err := AcquireLock(path, 0)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	next, err := AcquireLock(path, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("reacquire: %v", err)
	}
	if err := next.Release(); err != nil {
		t.Fatalf("second release: %v", err)
	}
}
