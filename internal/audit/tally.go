package audit

import (
	"sync"
	"time"
)

// Tally aggregates repeated records of one kind that a process on the host could cause without
// limit, such as proxy authentication failures or connections refused at the connection limit.
// The first is recorded at once; later ones are counted and recorded once a minute, and the rest
// when the tally is closed.
type Tally struct {
	mu     sync.Mutex
	record func(count int) // fixed by NewTally; nil disables recording
	// After schedules the end of a one-minute window; tests replace it to end windows themselves.
	After   func(d time.Duration, f func()) (stop func() bool)
	stop    func() bool
	pending int
	window  bool // a one-minute window is counting
	closed  bool
}

// NewTally returns a tally that records with record, which is fixed for the life of the tally.
// A nil record makes a tally that records nothing: it keeps no pending count and starts no timer.
// The tally calls record with its lock held, so record must not call Add, tick or Close.
func NewTally(record func(count int)) *Tally { return &Tally{record: record} }

// Add counts one occurrence.
func (a *Tally) Add() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.record == nil || a.closed {
		return
	}
	if a.window {
		a.pending++
		return
	}
	a.record(1)
	a.open()
}

func (a *Tally) open() {
	after := a.After
	if after == nil {
		after = func(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }
	}
	a.window = true
	a.stop = after(time.Minute, a.tick)
}

// tick ends a window: it records the occurrences counted in it and opens the next window, or
// closes the window when there were none, so that the next occurrence is recorded at once.
func (a *Tally) tick() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	if a.pending == 0 {
		a.window = false
		return
	}
	a.record(a.pending)
	a.pending = 0
	a.open()
}

// Close records the occurrences still counted and stops counting.
func (a *Tally) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	a.closed = true
	if a.stop != nil {
		a.stop()
	}
	if a.pending > 0 {
		a.record(a.pending)
	}
}
