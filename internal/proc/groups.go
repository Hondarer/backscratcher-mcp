package proc

import (
	"sync"
	"time"
)

// Groups records the process groups that backscratcher started (and, for terminal jobs, their
// sessions), so that the processes left in them can be killed when the session ends.
//
// os/exec kills a command's group only while its first process runs (cmd.Cancel). A command such as
// "server &" ends at once and leaves the server in the group, where nothing else would reach it.
// On Windows the Job Object of backscratcher covers this, and Groups does nothing.
//
// A group ID is the PID of the group's first process. Once every process of a group has exited, the
// ID may be given to an unrelated process, so entries are dropped as soon as their group is seen
// empty; an ID reused between that moment and the next check could still be signaled.
type Groups struct {
	mu  sync.Mutex
	ids map[int]group

	pruning bool // a goroutine is dropping the passwords of emptied groups

	watch *groupWatch // told every change of ids; nil unless Watch was called (Linux)

	// Replaceable by tests.
	alive         func(id int, session bool) bool
	kill          func(id int, e group)
	pruneInterval time.Duration
}

// passwordPruneInterval is how often a kept password is checked against its group.
const passwordPruneInterval = 10 * time.Second

// group is how a recorded group is killed.
type group struct {
	session  bool // the ID is that of a terminal session
	elevated bool // the group runs as root through sudo, and is also killed with sudo
	// password is the sudo password of an exec_sudo call that left processes in the group. It is
	// kept in memory only, to kill them with sudo -A when the session ends, and dropped once the
	// group is empty.
	password string
}

// NewGroups returns an empty record.
func NewGroups() *Groups {
	return &Groups{ids: map[int]group{}, alive: groupAlive, kill: killGroup, pruneInterval: passwordPruneInterval}
}

// Add records the process group (session false) or terminal session (session true) whose ID is id,
// and drops entries whose processes have all exited. A nil Groups records nothing.
func (g *Groups) Add(id int, session bool) { g.add(id, session, false) }

func (g *Groups) add(id int, session, elevated bool) {
	if g == nil || !supportsGroups {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	// The new group comes first, as the watcher can end it only once it knows it.
	g.ids[id] = group{session: session, elevated: elevated}
	g.watch.add(id, g.ids[id])
	for old, e := range g.ids {
		if old != id && !g.alive(old, e.session) {
			g.drop(old)
		}
	}
}

// drop removes id from the record. The caller holds g.mu.
func (g *Groups) drop(id int) {
	delete(g.ids, id)
	g.watch.remove(id)
}

// keepPassword keeps password with the recorded group id if processes are left in it, so that the
// group can be killed with sudo -A at the end of the session. An empty group keeps nothing.
func (g *Groups) keepPassword(id int, password string) {
	if g == nil || password == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.ids[id]
	if !ok || !e.elevated || !g.alive(id, e.session) {
		return
	}
	e.password = password
	g.ids[id] = e
	if !g.pruning {
		g.pruning = true
		go g.prunePasswords()
	}
}

// prunePasswords drops the entries (and passwords) whose groups have become empty, until no
// password is kept.
func (g *Groups) prunePasswords() {
	for {
		time.Sleep(g.pruneInterval)
		g.mu.Lock()
		kept := false
		for id, e := range g.ids {
			if e.password == "" {
				continue
			}
			if g.alive(id, e.session) {
				kept = true
			} else {
				g.drop(id)
			}
		}
		if !kept {
			g.pruning = false
			g.mu.Unlock()
			return
		}
		g.mu.Unlock()
	}
}

// Kill sends SIGKILL to the processes left in the recorded group or session id, if any.
func (g *Groups) Kill(id int) {
	if g == nil {
		return
	}
	g.mu.Lock()
	e, ok := g.ids[id]
	g.mu.Unlock()
	if ok {
		g.kill(id, e)
	}
}

// KillAll sends SIGKILL to the processes left in every recorded group and session. The server calls
// it when the session ends.
func (g *Groups) KillAll() {
	if g == nil {
		return
	}
	g.mu.Lock()
	ids := g.ids
	g.ids = map[int]group{}
	g.mu.Unlock()
	for id, e := range ids {
		g.kill(id, e)
		// The watcher forgets a group only now, so that it ends the remaining ones if backscratcher is
		// killed before this loop is done. A group added again with the same ID meanwhile stays.
		g.mu.Lock()
		if _, again := g.ids[id]; !again {
			g.watch.remove(id)
		}
		g.mu.Unlock()
	}
}
