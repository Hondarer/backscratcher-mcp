package proc

import "github.com/hondarer/remote-hands-mcp/internal/procfs"

func isZombie(pid int) bool {
	st, ok := procfs.ReadStat(pid)
	return ok && st.State == "Z"
}
