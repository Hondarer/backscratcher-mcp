package remotedns

import (
	"fmt"
	"io"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

const usage = `usage: backscratcher remote-dns COMMAND

Remove resolver settings left by a --remote-dns-configure server that did not exit cleanly
(Windows and Linux).

Exit status: 0 success, 1 failure, 2 wrong usage.
`

const cleanupUsage = `usage: backscratcher remote-dns cleanup

Remove resolver settings left by a --remote-dns-configure server that did not exit cleanly.
On Windows this needs an elevated administrator session and removes stale NRPT rules and the
loopback default route when no running backscratcher owns a rule. On Linux this needs root
and restores the original /etc/resolv.conf content unless something else changed the file
since. A change still owned by a running backscratcher is left in place. One line is printed
for each change and each item left in place. When nothing changed and nothing was left in
place, it prints "nothing to clean up".

Exit status: 0 success, 1 failure, 2 wrong usage.
`

// Main runs backscratcher remote-dns and returns the exit code.
func Main(args []string, cio cmdline.IO) int {
	g := cmdline.Group{Prog: "backscratcher remote-dns", Usage: usage, Commands: []cmdline.Command{
		{Name: "cleanup", Summary: "remove resolver settings left by a --remote-dns-configure server that did not exit cleanly", Run: cleanupMain},
	}}
	return g.Run(args, cio)
}

func cleanupMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher remote-dns cleanup", cleanupUsage)
	fs.Interleave = true
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	return runCleanup(cio)
}

// writeCleanupResult prints one line per change, then one line per item left in place (kind is
// "rule" on Windows and "state file" on Linux). With neither, it prints that there was nothing to
// clean up.
func writeCleanupResult(w io.Writer, kind string, changes []string, left []keptRule) {
	if len(changes) == 0 && len(left) == 0 {
		fmt.Fprintln(w, "nothing to clean up")
		return
	}
	for _, line := range changes {
		fmt.Fprintln(w, line)
	}
	for _, rule := range left {
		fmt.Fprintf(w, "%s %s is in use by backscratcher (pid %d); left in place\n", kind, rule.Name, rule.PID)
	}
}
