package bridge

import (
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// The test binary also acts as the helper that env_init runs to capture the environment.
func TestMain(m *testing.M) { testutil.Main(m) }
