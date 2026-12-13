package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// A journalctl that takes longer than the server's command timeout finishes when timeout_sec is longer.
func TestLogQueryTimeoutSecAboveDefaultTimeout(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nsleep 2\necho '{\"__CURSOR\":\"c1\",\"MESSAGE\":\"slow entry\",\"__REALTIME_TIMESTAMP\":\"1700000000000000\",\"PRIORITY\":\"6\"}'\n"
	if err := os.WriteFile(filepath.Join(dir, "journalctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	d.Cfg.DefaultTimeout = time.Second
	d.Cfg.MaxTimeout = time.Minute

	// timeout_sec 20 is above the 1 s command timeout: the 2 s command completes.
	_, out, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 1, TimeoutSec: 20})
	if err != nil || len(out.Entries) != 1 || out.Entries[0].Message != "slow entry" || out.Incomplete {
		t.Fatalf("timeout_sec above the command timeout: %+v, %v", out, err)
	}
	// Without timeout_sec the command timeout applies and the slow journalctl is cut off.
	_, out, err = d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 1})
	if err == nil && len(out.Entries) == 1 {
		t.Errorf("the command timeout of 1 s did not apply: %+v", out)
	}
}
