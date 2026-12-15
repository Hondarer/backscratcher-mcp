//go:build !windows

package remotedns

import (
	"fmt"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func runCleanup(cio cmdline.IO) int {
	fmt.Fprintln(cio.Stderr, "remote-dns cleanup is supported on Windows only")
	return cmdline.ExitFailure
}
