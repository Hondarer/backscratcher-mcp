package main

import (
	"flag"
	"io"
	"testing"
)

func TestParseFlagsJobLimits(t *testing.T) {
	parse := func(args ...string) (maxJobs, maxExec int, err error) {
		t.Helper()
		fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		cfg, _, err := parseFlags(fs, args)
		return cfg.MaxJobs, cfg.MaxExec, err
	}

	jobs, exec, err := parse("--mcp")
	if err != nil {
		t.Fatal(err)
	}
	if jobs != 32 || exec != 16 {
		t.Fatalf("defaults jobs=%d exec=%d, want 32 and 16", jobs, exec)
	}

	jobs, exec, err = parse("--mcp", "--max-jobs", "7", "--max-exec", "3")
	if err != nil {
		t.Fatal(err)
	}
	if jobs != 7 || exec != 3 {
		t.Fatalf("flags jobs=%d exec=%d, want 7 and 3", jobs, exec)
	}

	jobs, exec, err = parse("--mcp", "--max-jobs", "0", "--max-exec", "0")
	if err != nil {
		t.Fatal(err)
	}
	if jobs != 0 || exec != 0 {
		t.Fatalf("zero jobs=%d exec=%d, want 0 and 0", jobs, exec)
	}

	_, _, err = parse("--mcp", "--max-jobs=-1")
	if err == nil || err.Error() != "max-jobs must not be negative: -1" {
		t.Fatalf("max-jobs err = %v", err)
	}
	_, _, err = parse("--mcp", "--max-exec=-2")
	if err == nil || err.Error() != "max-exec must not be negative: -2" {
		t.Fatalf("max-exec err = %v", err)
	}
}
