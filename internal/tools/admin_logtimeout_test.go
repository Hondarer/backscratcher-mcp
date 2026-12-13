package tools

import (
	"context"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
)

// The deadline that timeout_sec sets, not the server's command timeout, bounds each read of the log.
func TestLogTimeoutFollowsDeadline(t *testing.T) {
	d := &Deps{Cfg: config.Default()}
	d.Cfg.DefaultTimeout = time.Second
	if got := d.logTimeout(context.Background()); got != time.Second {
		t.Errorf("without a deadline: %v, want the command timeout", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if got := d.logTimeout(ctx); got < 50*time.Second || got > time.Minute {
		t.Errorf("deadline 1m with command timeout 1s: %v", got)
	}
	past, cancelPast := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelPast()
	if got := d.logTimeout(past); got <= 0 {
		t.Errorf("expired deadline: %v", got)
	}
}
