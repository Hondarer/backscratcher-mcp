package sessionenv

import (
	"context"
	"sync"
	"sync/atomic"
)

// Store holds the current immutable session environment snapshot.
type Store struct {
	current atomic.Pointer[Snapshot]
	lock    chan struct{}
}

// NewStore creates a session environment store with an available initialization lock.
func NewStore() *Store {
	lock := make(chan struct{}, 1)
	lock <- struct{}{}
	return &Store{lock: lock}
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

// Replace atomically installs snapshot. Empty snapshots are stored as none.
func (s *Store) Replace(snapshot *Snapshot) {
	if snapshot != nil && len(snapshot.Set) == 0 && len(snapshot.Unset) == 0 {
		snapshot = nil
	}
	s.current.Store(snapshot)
}

// Clear removes the current snapshot.
func (s *Store) Clear() {
	s.current.Store(nil)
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
