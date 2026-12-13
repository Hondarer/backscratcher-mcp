package sessionenv

import (
	"context"
	"sync"
	"sync/atomic"
)

// Initialization states reported by Info.
const (
	StateInitializing = "initializing"
	StateReady        = "ready"
	StateFailed       = "failed"
)

// Sources of the current state reported by Info.
const (
	SourceStartup = "startup"
	SourceEnvInit = "env_init"
)

// Info is a consistent view of the session environment and its initialization state.
type Info struct {
	// State is StateInitializing while startup initialization runs, StateFailed after it fails
	// (until env_init succeeds or env_clear runs), and StateReady otherwise.
	State string
	// Source is SourceStartup or SourceEnvInit, empty before any initialization started and after env_clear.
	Source string
	// Failure describes why startup initialization failed; set only in StateFailed.
	Failure  string
	Snapshot *Snapshot
}

// Store holds the current immutable session environment snapshot and the initialization state.
// Startup initialization closes a barrier that exec_run, job_start, env_init and env_clear wait for.
type Store struct {
	current atomic.Pointer[Snapshot]
	startup atomic.Pointer[Snapshot] // the trusted result of --init-command; env_init and env_clear leave it
	lock    chan struct{}

	mu      sync.Mutex
	state   string
	source  string
	failure string
	barrier chan struct{} // closed when no startup initialization is pending
}

// NewStore creates a session environment store with an available initialization lock.
func NewStore() *Store {
	lock := make(chan struct{}, 1)
	lock <- struct{}{}
	barrier := make(chan struct{})
	close(barrier)
	return &Store{lock: lock, state: StateReady, barrier: barrier}
}

// Get returns the current non-empty snapshot without acquiring a lock.
func (s *Store) Get() *Snapshot {
	if s == nil {
		return nil
	}
	snapshot := s.current.Load()
	if snapshot == nil || len(snapshot.Set) == 0 && len(snapshot.Unset) == 0 {
		return nil
	}
	return snapshot
}

// Startup returns the snapshot --init-command produced (administrator configuration, trusted), or nil.
// Unlike Get, it is not replaced by env_init or discarded by env_clear.
func (s *Store) Startup() *Snapshot {
	if s == nil {
		return nil
	}
	return s.startup.Load()
}

// Info returns the snapshot together with the state, read consistently.
func (s *Store) Info() Info {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Info{State: s.state, Source: s.source, Failure: s.failure, Snapshot: s.Get()}
}

// Replace atomically installs snapshot as the result of env_init. Empty snapshots are stored as none.
// It ends a failed startup initialization.
func (s *Store) Replace(snapshot *Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store(snapshot)
	s.state, s.source, s.failure = StateReady, SourceEnvInit, ""
}

// Clear removes the current snapshot and ends a failed startup initialization (env_clear).
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current.Store(nil)
	s.state, s.source, s.failure = StateReady, "", ""
}

func (s *Store) store(snapshot *Snapshot) {
	if snapshot != nil && len(snapshot.Set) == 0 && len(snapshot.Unset) == 0 {
		snapshot = nil
	}
	s.current.Store(snapshot)
}

// BeginStartup marks startup initialization as pending. It must be called before the server
// serves requests, so that waiting tools never see a half-initialized environment.
func (s *Store) BeginStartup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state, s.source, s.failure = StateInitializing, SourceStartup, ""
	s.barrier = make(chan struct{})
}

// FinishStartup ends startup initialization. A non-empty failure leaves the environment as it was
// and puts the store in StateFailed; otherwise snapshot becomes the session environment.
func (s *Store) FinishStartup(snapshot *Snapshot, failure string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if failure == "" {
		s.store(snapshot)
		s.startup.Store(snapshot)
		s.state, s.source, s.failure = StateReady, SourceStartup, ""
	} else {
		s.state, s.source, s.failure = StateFailed, SourceStartup, failure
	}
	select {
	case <-s.barrier:
	default:
		close(s.barrier)
	}
}

// StartupDone returns a channel that is closed when no startup initialization is pending.
func (s *Store) StartupDone() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.barrier
}

// Lock serializes session environment initialization. The returned unlock function is safe to call once.
func (s *Store) Lock(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.lock:
	}
	if err := ctx.Err(); err != nil {
		s.lock <- struct{}{}
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() { s.lock <- struct{}{} })
	}, nil
}
