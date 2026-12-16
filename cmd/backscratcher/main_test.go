package main

import (
	"os"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// The default local audit log of the bridges and sessions the tests start goes to a temporary directory.
func TestMain(m *testing.M) { os.Exit(testutil.RunIsolated(m)) }
