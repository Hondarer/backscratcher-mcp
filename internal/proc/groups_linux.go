package proc

import (
	"syscall"

	"github.com/hondarer/backscratcher-mcp/internal/procfs"
)

// killSession kills every process of session sid. An interactive shell in a terminal job puts each
// pipeline in a process group of its own, which a signal to the first group does not reach. The scan
// repeats, up to five times, while it still finds processes, as killed processes may have forked.
func killSession(sid int) {
	for range 5 {
		if killSessionOnce(sid) == 0 {
			return
		}
	}
}

func killSessionOnce(sid int) (found int) {
	pids, _ := procfs.PIDs()
	for _, pid := range pids {
		if st, ok := procfs.ReadStat(pid); ok && st.Session == sid && st.State != "Z" {
			syscall.Kill(pid, syscall.SIGKILL)
			found++
		}
	}
	return found
}

// sessionAlive reports whether a process other than a zombie is left in session sid.
func sessionAlive(sid int) bool {
	pids, _ := procfs.PIDs()
	for _, pid := range pids {
		if st, ok := procfs.ReadStat(pid); ok && st.Session == sid && st.State != "Z" {
			return true
		}
	}
	return false
}
