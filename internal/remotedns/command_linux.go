package remotedns

import (
	"fmt"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func runCleanup(cio cmdline.IO) int {
	if geteuid() != 0 {
		fmt.Fprintln(cio.Stderr, "remote-dns cleanup restores /etc/resolv.conf and needs root")
		return cmdline.ExitFailure
	}
	changes, left, err := cleanupResolver(func(string) {})
	if err != nil {
		fmt.Fprintf(cio.Stderr, "remote-dns cleanup: %v\n", err)
		if len(changes) == 0 && len(left) == 0 {
			return cmdline.ExitFailure
		}
		writeCleanupResult(cio.Stdout, "state file", changes, left)
		return cmdline.ExitFailure
	}
	writeCleanupResult(cio.Stdout, "state file", changes, left)
	return cmdline.ExitOK
}
