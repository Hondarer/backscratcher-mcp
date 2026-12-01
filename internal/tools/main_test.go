package tools

import (
	"os"
	"testing"

	"github.com/hondarer/remote-hands-mcp/internal/askpass"
	"github.com/hondarer/remote-hands-mcp/internal/sessionenv"
)

func TestMain(m *testing.M) {
	if ran, code := askpass.Serve(); ran {
		os.Exit(code)
	}
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	os.Exit(m.Run())
}
