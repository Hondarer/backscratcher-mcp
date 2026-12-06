// Package sessionenv captures environment changes made by setup commands. It stores a diff instead
// of a full environment so later processes inherit their current base while applying only setup
// changes; working directories, shell functions, aliases, and shell options remain process-local.
// The helper requires both a capture environment variable and one fixed argument so a nested
// backscratcher process cannot accidentally act as the writer. Its output directory and executable
// path are passed in environment variables to avoid shell-specific path quoting rules. The diff
// The diff ignores names starting with "=", PWD, OLDPWD, SHLVL, _,
// BACKSCRATCHER_ENV_CAPTURE, BACKSCRATCHER_ENV_CAPTURE_EXE, PSModulePath, and
// PSExecutionPolicyPreference so hidden or shell-maintained values do not carry over.
package sessionenv

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

const (
	captureEnvName    = "BACKSCRATCHER_ENV_CAPTURE"
	captureExeEnvName = "BACKSCRATCHER_ENV_CAPTURE_EXE"
	captureBeforeArg  = "__capture-env-before"
	captureAfterArg   = "__capture-env"
	captureBeforeFile = "before.json"
	captureAfterFile  = "after.json"
	captureVersion    = 1
	maxCaptureBytes   = 8 << 20
)

// Serve writes the current process environment when backscratcher is invoked as the capture helper.
// It writes no standard output; when ran is true, the caller should exit with code.
func Serve() (ran bool, code int) {
	dir := os.Getenv(captureEnvName)
	if dir == "" || len(os.Args) != 2 {
		return false, 0
	}
	var file string
	switch os.Args[1] {
	case captureBeforeArg:
		file = captureBeforeFile
	case captureAfterArg:
		file = captureAfterFile
	default:
		return false, 0
	}
	if err := writeCapture(filepath.Join(dir, file), os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "backscratcher env capture:", err)
		return true, 1
	}
	return true, 0
}

type captureFile struct {
	Version int               `json:"version"`
	Env     map[string]string `json:"env"`
	Skipped int               `json:"skipped"`
}

func writeCapture(path string, entries []string) error {
	env, skipped := captureEnvironment(entries)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	encodeErr := json.NewEncoder(f).Encode(captureFile{Version: captureVersion, Env: env, Skipped: skipped})
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}

func captureEnvironment(entries []string) (map[string]string, int) {
	env := make(map[string]string, len(entries))
	keys := make(map[string]string, len(entries))
	skipped := 0
	for _, entry := range entries {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || name == "" {
			continue
		}
		if !utf8.ValidString(name) || !utf8.ValidString(value) {
			skipped++
			continue
		}
		key := canonicalName(name)
		if previous, exists := keys[key]; exists {
			delete(env, previous)
		}
		keys[key] = name
		env[name] = value
	}
	return env, skipped
}

// Capture holds the temporary directory and environment used to run the capture helper.
type Capture struct {
	Dir      string
	ExtraEnv map[string]string
}

// Prepare creates an owner-only directory and returns the helper environment for a process spec.
func Prepare() (*Capture, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("get capture executable: %w", err)
	}
	dir, err := os.MkdirTemp("", "backscratcher-envcapture-")
	if err != nil {
		return nil, fmt.Errorf("create capture directory: %w", err)
	}
	cleanup := func(cause error) (*Capture, error) {
		_ = removeCaptureDir(dir)
		return nil, cause
	}
	if err := ownerdir.Restrict(dir); err != nil {
		return cleanup(fmt.Errorf("restrict capture directory: %w", err))
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return cleanup(fmt.Errorf("resolve capture directory: %w", err))
	}
	return &Capture{
		Dir: dir,
		ExtraEnv: map[string]string{
			captureEnvName:    dir,
			captureExeEnvName: exe,
		},
	}, nil
}

// ReadBefore returns the environment captured immediately before the setup command.
func (c *Capture) ReadBefore() (map[string]string, error) {
	return c.read(captureBeforeFile)
}

// ReadAfter returns the environment captured immediately after the setup command.
func (c *Capture) ReadAfter() (map[string]string, error) {
	return c.read(captureAfterFile)
}

func (c *Capture) read(file string) (map[string]string, error) {
	if c == nil {
		return nil, errors.New("capture is nil")
	}
	if c.Dir == "" {
		return nil, errors.New("capture directory is empty")
	}
	f, err := os.Open(filepath.Join(c.Dir, file))
	if err != nil {
		return nil, fmt.Errorf("open capture file: %w", err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxCaptureBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read capture file: %w", err)
	}
	if len(b) > maxCaptureBytes {
		return nil, fmt.Errorf("capture file exceeds %d bytes", maxCaptureBytes)
	}
	var data captureFile
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("decode capture file: %w", err)
	}
	if data.Version != captureVersion {
		return nil, fmt.Errorf("unsupported capture version %d", data.Version)
	}
	if data.Env == nil {
		return nil, errors.New("capture file has no environment object")
	}
	return data.Env, nil
}

// Cleanup removes the capture directory.
func (c *Capture) Cleanup() error {
	if c == nil || c.Dir == "" {
		return nil
	}
	return removeCaptureDir(c.Dir)
}
