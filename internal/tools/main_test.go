package tools

import (
	"os"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

// windowsTestServiceArg is the first argument when the Service Control Manager
// starts this test binary as the service under test. It is not a flag: the
// process exits before the testing package parses flags.
const windowsTestServiceArg = "backscratcher-test-service"

func TestMain(m *testing.M) {
	// TestSvcControlWindowsServiceTimeout registers this binary as a service.
	// The service reports STOP_PENDING and exits only after a fixed delay.
	if len(os.Args) >= 2 && os.Args[1] == windowsTestServiceArg {
		os.Exit(runWindowsTestService(os.Args))
	}
	if ran, code := askpass.Serve(); ran {
		os.Exit(code)
	}
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	if os.Getenv(cpuBurnEnv) != "" {
		burnCPU()
	}
	os.Exit(m.Run())
}
