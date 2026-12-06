package proc

import "sync"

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
}

// group is how a recorded group is killed.
type group struct {
	session  bool // the ID is that of a terminal session
	elevated bool // the group runs as root through sudo, and is also killed with sudo -n
}

// NewGroups returns an empty record.
func NewGroups() *Groups { return &Groups{ids: map[int]group{}} }

// Add records the process group (session false) or terminal session (session true) whose ID is id,
// and drops entries whose processes have all exited. A nil Groups records nothing.
func (g *Groups) Add(id int, session bool) { g.add(id, session, false) }

func (g *Groups) add(id int, session, elevated bool) {
	if g == nil || !supportsGroups {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for old, e := range g.ids {
		if !groupAlive(old, e.session) {
			delete(g.ids, old)
		}
	}
	g.ids[id] = group{session: session, elevated: elevated}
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
		killGroup(id, e)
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
		killGroup(id, e)
	}
}
