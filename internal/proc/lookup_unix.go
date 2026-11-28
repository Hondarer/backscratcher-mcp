//go:build !windows

package proc

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// lookupPath mirrors os/exec.LookPath while reading PATH from the child environment. Session setup
// can change PATH, so argv must resolve against the environment that Command will pass to the child.
func lookupPath(file string, env []string) (string, error) {
	if strings.Contains(file, "/") {
		return file, nil
	}
	path := envValue(env, "PATH", false)
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			dir = "."
		}
		candidate := filepath.Join(dir, file)
		found, err := exec.LookPath(candidate)
		if err == nil || errors.Is(err, exec.ErrDot) {
			return found, err
		}
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}
