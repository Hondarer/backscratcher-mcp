//go:build windows

package remotedns

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

const cleanupNeedsAdmin = "remote-dns cleanup changes the machine's resolver and needs an elevated administrator session"

func runCleanup(cio cmdline.IO) int {
	if !windows.GetCurrentProcessToken().IsElevated() {
		fmt.Fprintln(cio.Stderr, cleanupNeedsAdmin)
		return cmdline.ExitFailure
	}
	self, err := executableBase()
	if err != nil {
		fmt.Fprintf(cio.Stderr, "remote-dns cleanup: %v\n", err)
		return cmdline.ExitFailure
	}
	changes, left, err := cleanupResolver(context.Background(), self)
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			fmt.Fprintf(cio.Stderr, "%s (%v)\n", cleanupNeedsAdmin, err)
		} else {
			fmt.Fprintf(cio.Stderr, "remote-dns cleanup: %v\n", err)
		}
		return cmdline.ExitFailure
	}
	writeCleanupResult(cio.Stdout, "rule", changes, left)
	return cmdline.ExitOK
}
