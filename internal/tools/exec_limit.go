package tools

import (
	"errors"
	"fmt"
	"sync"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// execSlots is a non-blocking semaphore for exec_run and exec_sudo.
// A nil *execSlots (limit 0) allows every acquire.
type execSlots struct {
	mu      sync.Mutex
	limit   int
	running int
}

// tryAcquire takes one slot without waiting. On success release gives it back.
// When the semaphore is full, running and limit describe the refusal.
func (s *execSlots) tryAcquire() (release func(), running, limit int, ok bool) {
	if s == nil || s.limit <= 0 {
		return func() {}, 0, 0, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running >= s.limit {
		return nil, s.running, s.limit, false
	}
	s.running++
	return func() {
		s.mu.Lock()
		s.running--
		s.mu.Unlock()
	}, s.running, s.limit, true
}

// execLimiter returns the semaphore, creating it once from Cfg.MaxExec.
// A MaxExec of 0 leaves it nil, which tryAcquire treats as unlimited.
func (d *Deps) execLimiter() *execSlots {
	d.execOnce.Do(func() {
		if d.Cfg.MaxExec > 0 {
			d.execSlots = &execSlots{limit: d.Cfg.MaxExec}
		}
	})
	return d.execSlots
}

// acquireExec takes one exec_run or exec_sudo slot without waiting and returns the function
// that gives it back when the call returns. A MaxExec of 0 is unlimited. Commands that
// investigation tools start internally do not call this.
func (d *Deps) acquireExec() (func(), error) {
	release, running, limit, ok := d.execLimiter().tryAcquire()
	if !ok {
		return nil, d.tooManyExec(running, limit)
	}
	return release, nil
}

// tooManyExec is the error exec_run and exec_sudo return when --max-exec is full.
// The job_stop hint is included only while background jobs are running.
func (d *Deps) tooManyExec(running, limit int) error {
	msg := fmt.Sprintf("too many running commands (%d/%d, --max-exec); wait for one to finish", running, limit)
	if d.Jobs != nil {
		if list := d.Jobs.RunningList(); list != "" {
			msg += ", or stop a background job with job_stop: " + list
		}
	}
	return failure.Temporary(failure.Unknown).Wrap(errors.New(msg))
}
