//go:build !linux && !windows

package proc

import (
	"os"
	"testing"

	"github.com/hondarer/remote-hands-mcp/internal/sessionenv"
)

func TestMain(m *testing.M) {
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	os.Exit(m.Run())
}
