package sessionenv

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestStoreReplaceConcurrentReads(t *testing.T) {
	store := NewStore()
	one := &Snapshot{Set: map[string]string{"SESSIONENV_VALUE": "one"}}
	two := &Snapshot{Set: map[string]string{"SESSIONENV_VALUE": "two"}}
	store.Replace(one)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				snapshot := store.Get()
				if snapshot == nil {
					t.Error("Get returned nil during replacement")
					return
				}
				value := snapshot.Set["SESSIONENV_VALUE"]
				if value != "one" && value != "two" {
					t.Errorf("Get observed partial snapshot value %q", value)
					return
				}
			}
		}()
	}
	for range 1000 {
		store.Replace(two)
		store.Replace(one)
	}
	wg.Wait()
}

func TestStoreEmptySnapshotBehavesLikeNone(t *testing.T) {
	store := NewStore()
	store.Replace(&Snapshot{Set: map[string]string{}, Added: []string{"metadata-only"}})
	if got := store.Get(); got != nil {
		t.Fatalf("Get() = %#v, want nil for an empty snapshot", got)
	}
	store.Replace(&Snapshot{Set: map[string]string{"A": "1"}})
	store.Replace(&Snapshot{})
	if got := store.Get(); got != nil {
		t.Fatalf("Get() = %#v after empty replacement, want nil", got)
	}
	store.Replace(&Snapshot{Set: map[string]string{"A": "1"}})
	store.Clear()
	if got := store.Get(); got != nil {
		t.Fatalf("Get() = %#v after Clear(), want nil", got)
	}
}

func TestStoreLockWaitsInOrder(t *testing.T) {
	store := NewStore()
	firstUnlock, err := store.Lock(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer firstUnlock()

	started := make(chan struct{})
	acquired := make(chan func(), 1)
	go func() {
		close(started)
		unlock, lockErr := store.Lock(context.Background())
		if lockErr == nil {
			acquired <- unlock
		}
	}()
	<-started
	select {
	case <-acquired:
		t.Fatal("second Lock acquired before the first unlock")
	case <-time.After(30 * time.Millisecond):
	}

	firstUnlock()
	select {
	case secondUnlock := <-acquired:
		secondUnlock()
	case <-time.After(time.Second):
		t.Fatal("second Lock did not acquire after the first unlock")
	}
}

func TestStoreLockCancelledWait(t *testing.T) {
	store := NewStore()
	unlock, err := store.Lock(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Lock(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Lock() error = %v, want context.Canceled", err)
	}

	unlock()
	checkUnlock, err := store.Lock(context.Background())
	if err != nil {
		t.Fatalf("Lock() after cancelled waiter = %v", err)
	}
	checkUnlock()
}
