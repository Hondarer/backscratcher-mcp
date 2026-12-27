package tools

import (
	"context"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Bounds of the sample_ms argument of the tools that measure a rate (sys_get_info, proc_list,
// proc_inspect, disk_list and net_list_interfaces).
const (
	minSampleMS = 100
	maxSampleMS = 5000
)

// errSampleMS is the error of an out-of-range sample_ms.
var errSampleMS = failure.Errorf(failure.Invalid, "sample_ms must be 0 or between 100 and 5000")

// validateSampleMS accepts 0 (no sampling) and values from minSampleMS to maxSampleMS.
func validateSampleMS(ms int) error {
	if ms == 0 || (ms >= minSampleMS && ms <= maxSampleMS) {
		return nil
	}
	return errSampleMS
}

// sampleTwice reads, waits ms milliseconds and reads again. elapsed is the monotonic time between the
// starts of the two reads, so that a slow read (a full process listing) offsets both counters alike.
// A cancelled ctx ends the wait with its error.
func sampleTwice[T any](ctx context.Context, ms int, read func(context.Context) (T, error)) (first, second T, elapsed time.Duration, err error) {
	if err = ctx.Err(); err != nil {
		return
	}
	t0 := time.Now()
	if first, err = read(ctx); err != nil {
		return
	}
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		err = ctx.Err()
		return
	case <-timer.C:
	}
	t1 := time.Now()
	if second, err = read(ctx); err != nil {
		return
	}
	return first, second, t1.Sub(t0), nil
}

// sampledMS is the elapsed time as the whole milliseconds that sampled_ms reports.
func sampledMS(elapsed time.Duration) int64 { return elapsed.Milliseconds() }

// round1 rounds to one decimal place.
func round1(v float64) float64 { return float64(int64(v*10+0.5)) / 10 }
