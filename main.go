package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const usageText = `usage: flockrun [options] <lock-path> -- <command> [args...]

Options:
  -timeout duration   maximum time to wait for the lock (0 waits forever)
  -quiet              suppress status messages
`

type config struct {
	lockPath string
	command  []string
	timeout  time.Duration
	quiet    bool
}

func parseArgs(args []string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.DurationVar(&cfg.timeout, "timeout", 0, "maximum time to wait for the lock")
	fs.BoolVar(&cfg.quiet, "quiet", false, "suppress status messages")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	rest := fs.Args()
	if len(rest) < 3 {
		return cfg, errors.New("missing lock path or command")
	}
	cfg.lockPath = rest[0]
	if rest[1] != "--" {
		return cfg, errors.New("expected -- before command")
	}
	cfg.command = rest[2:]
	if cfg.lockPath == "" {
		return cfg, errors.New("lock path is empty")
	}
	if len(cfg.command) == 0 {
		return cfg, errors.New("command is empty")
	}
	if cfg.timeout < 0 {
		return cfg, errors.New("timeout must be zero or positive")
	}
	return cfg, nil
}

func run(cfg config, stdout, stderr io.Writer) int {
	if !cfg.quiet {
		fmt.Fprintf(stderr, "waiting for lock %s\n", cfg.lockPath)
	}
	lock, err := AcquireLock(cfg.lockPath, cfg.timeout)
	if err != nil {
		fmt.Fprintf(stderr, "flockrun: %v\n", err)
		return 1
	}
	defer lock.Release()

	if !cfg.quiet {
		fmt.Fprintf(stderr, "lock acquired; running %s\n", cfg.command[0])
	}
	cmd := exec.Command(cfg.command[0], cfg.command[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err = cmd.Run()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	fmt.Fprintf(stderr, "flockrun: %v\n", err)
	return 1
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprint(os.Stderr, usageText)
		fmt.Fprintf(os.Stderr, "flockrun: %v\n", err)
		os.Exit(2)
	}
	os.Exit(run(cfg, os.Stdout, os.Stderr))
}
