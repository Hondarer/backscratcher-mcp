package audit

import (
	"testing"
	"time"
)

func TestTallyNilRecordRecordsNothing(t *testing.T) {
	a := NewTally(nil)
	timers := 0
	a.After = func(time.Duration, func()) func() bool {
		timers++
		return func() bool { return true }
	}
	a.Add()
	a.Add()
	a.tick()
	a.Close()
	if timers != 0 || a.pending != 0 || a.window {
		t.Fatalf("timers=%d pending=%d window=%v, want nothing kept", timers, a.pending, a.window)
	}
}

func TestTallyPendingDeliveredOnClose(t *testing.T) {
	var got []int
	a := NewTally(func(n int) { got = append(got, n) })
	a.After = func(time.Duration, func()) func() bool { return func() bool { return true } }
	a.Add()
	a.Add()
	a.Add()
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("after Add: %v, want [1]", got)
	}
	a.Close()
	a.Close()
	if len(got) != 2 || got[1] != 2 {
		t.Fatalf("after Close: %v, want [1 2]", got)
	}
	a.Add()
	if len(got) != 2 {
		t.Fatalf("recorded after Close: %v", got)
	}
}
