package tools

import (
	"os"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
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
