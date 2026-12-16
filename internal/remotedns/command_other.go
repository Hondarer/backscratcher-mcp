//go:build !windows && !linux

package remotedns

import (
	"fmt"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func runCleanup(cio cmdline.IO) int {
	fmt.Fprintln(cio.Stderr, "remote-dns cleanup is supported on Windows and Linux only")
	return cmdline.ExitFailure
}
