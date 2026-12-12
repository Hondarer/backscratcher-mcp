//go:build !windows

package proc

import (
	"sync"
	"testing"
	"time"
)

// fakeGroups returns Groups whose liveness and kill are controlled by the test.
func fakeGroups(alive map[int]bool, killed *[]group) (*Groups, *sync.Mutex) {
	var mu sync.Mutex
	g := NewGroups()
	g.pruneInterval = 10 * time.Millisecond
	g.alive = func(id int, _ bool) bool { mu.Lock(); defer mu.Unlock(); return alive[id] }
	g.kill = func(id int, e group) { mu.Lock(); defer mu.Unlock(); *killed = append(*killed, e) }
	return g, &mu
}

func hasEntry(g *Groups, id int) (group, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.ids[id]
	return e, ok
}

func TestKeepPasswordOfAliveGroup(t *testing.T) {
	var killed []group
	alive := map[int]bool{4242: true}
	g, mu := fakeGroups(alive, &killed)
	g.add(4242, false, true)
	g.keepPassword(4242, "pw")
	if e, _ := hasEntry(g, 4242); e.password != "pw" {
		t.Fatalf("password not kept: %+v", e)
	}
	g.KillAll()
	mu.Lock()
	defer mu.Unlock()
	if len(killed) != 1 || killed[0].password != "pw" || !killed[0].elevated {
		t.Fatalf("killed = %+v", killed)
	}
	if _, ok := hasEntry(g, 4242); ok {
		t.Fatal("entry stays after KillAll")
	}
}

func TestKeepPasswordSkipsEmptyGroupAndOtherEntries(t *testing.T) {
	var killed []group
	alive := map[int]bool{4242: false, 4243: true}
	g, _ := fakeGroups(alive, &killed)
	g.add(4242, false, true)
	g.keepPassword(4242, "pw")
	if e, _ := hasEntry(g, 4242); e.password != "" {
		t.Fatal("password kept for an empty group")
	}
	g.add(4243, false, false) // not elevated
	g.keepPassword(4243, "pw")
	if e, _ := hasEntry(g, 4243); e.password != "" {
		t.Fatal("password kept for a group that is not elevated")
	}
	g.keepPassword(4244, "pw") // unknown group
	g.keepPassword(4243, "")
}

func TestPasswordDroppedWhenGroupEmpties(t *testing.T) {
	var killed []group
	alive := map[int]bool{4242: true}
	g, mu := fakeGroups(alive, &killed)
	g.add(4242, false, true)
	g.keepPassword(4242, "pw")
	time.Sleep(50 * time.Millisecond)
	if e, ok := hasEntry(g, 4242); !ok || e.password != "pw" {
		t.Fatal("password dropped while the group has processes")
	}
	mu.Lock()
	alive[4242] = false
	mu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, ok := hasEntry(g, 4242); !ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("entry and password kept after the group emptied")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The pruner ends and starts again for the next password.
	for {
		g.mu.Lock()
		p := g.pruning
		g.mu.Unlock()
		if !p {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pruner keeps running with no password")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	alive[4243] = true
	mu.Unlock()
	g.add(4243, false, true)
	g.keepPassword(4243, "pw2")
	g.mu.Lock()
	p := g.pruning
	g.mu.Unlock()
	if !p {
		t.Fatal("pruner not restarted")
	}
}
