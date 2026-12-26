package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The tests build binaries, so the isolation of the state must leave the caches of the go command
// alone: with empty ones, every run downloads the modules and builds the packages again.
func TestGoCachesOutsideTestState(t *testing.T) {
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		t.Fatal("XDG_STATE_HOME is not set")
	}
	out, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range strings.Fields(string(out)) {
		if rel, err := filepath.Rel(state, dir); err == nil && filepath.IsLocal(rel) {
			t.Errorf("%s is in the state directory of the tests", dir)
		}
	}
}
