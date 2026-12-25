package sshpass

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Environment variables naming the clients that the wrappers run; by default "ssh" and "scp" are
// looked up in PATH, skipping the wrapper's own directory.
const (
	sshPathEnv = "BACKSCRATCHER_SSH_PATH"
	scpPathEnv = "BACKSCRATCHER_SCP_PATH"
)

// WrapperTool returns the client ("ssh" or "scp") that the backscratcher executable stands in for when
// it runs under the name argv0, or "" for any other name.
//
// VS Code Remote - SSH takes the path of an executable (remote.SSH.path) without arguments, and
// copies the server with the scp next to it, so links or copies of backscratcher named ssh and scp in
// a directory of their own stand in for both.
func WrapperTool(argv0 string) string {
	base := filepath.Base(argv0)
	if runtime.GOOS == "windows" {
		base = strings.TrimSuffix(strings.ToLower(base), ".exe")
	}
	switch base {
	case "ssh":
		return "ssh"
	case "scp":
		return "scp"
	}
	return ""
}

// selfMarker is in the content of every backscratcher executable, so that a copy of it (not only a
// link) named ssh or scp can be told from the real client.
var selfMarker = []byte("backscratcher/ssh-wrapper/self-marker/6c1f0e")

// isSelf reports whether path is the backscratcher executable self: the same file through a link, or
// a copy of backscratcher (found by its content).
func isSelf(path, self string) bool { return sameFile(path, self) || hasMarker(path) }

// hasMarker reports whether the file at path contains selfMarker. Files beyond maxMarkerScan bytes are
// not backscratcher.
func hasMarker(path string) bool {
	const maxMarkerScan = 256 << 20
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, 1<<20)
	keep := len(selfMarker) - 1 // The marker may straddle two reads.
	have := 0
	var scanned int64
	for scanned < maxMarkerScan {
		n, err := f.Read(buf[have:])
		have += n
		scanned += int64(n)
		if bytes.Contains(buf[:have], selfMarker) {
			return true
		}
		if err != nil {
			return false
		}
		if have > keep {
			copy(buf, buf[have-keep:have])
			have = keep
		}
	}
	return false
}

// wrapperDepthEnv counts the backscratcher wrappers that started each other. A wrapper that finds
// itself again (a script or a copy that stands in for ssh, for example) would otherwise run forever.
const (
	wrapperDepthEnv = "BACKSCRATCHER_WRAPPER_DEPTH"
	maxWrapperDepth = 3
)

// nextDepth returns the depth that a client started by this wrapper gets, or an error when the
// wrappers nest too deep.
func nextDepth(environ []string) (int, error) {
	n := 0
	for _, e := range environ {
		if k, v, ok := strings.Cut(e, "="); ok && envNameEqual(k, wrapperDepthEnv) {
			n, _ = strconv.Atoi(v)
		}
	}
	if n >= maxWrapperDepth {
		return 0, fmt.Errorf("backscratcher wrappers started each other %d times; ssh or scp in PATH is probably a copy or a script that runs backscratcher (set %s and %s to the real clients)", n, sshPathEnv, scpPathEnv)
	}
	return n + 1, nil
}

// withDepth returns environ with the wrapper depth set to n.
func withDepth(environ []string, n int) []string {
	out := make([]string, 0, len(environ)+1)
	for _, e := range environ {
		if k, _, ok := strings.Cut(e, "="); ok && envNameEqual(k, wrapperDepthEnv) {
			continue
		}
		out = append(out, e)
	}
	return append(out, wrapperDepthEnv+"="+strconv.Itoa(n))
}

// findTool returns the client to run: the path in env when set, otherwise name in PATH. The wrapper
// itself (through any link, or as a copy) is skipped, so a wrapper named ssh in PATH does not run itself.
func findTool(name, env, self string) (string, error) {
	if p := os.Getenv(env); p != "" {
		path, err := exec.LookPath(p)
		if err != nil {
			return "", fmt.Errorf("cannot find %s %q: %v", name, p, err)
		}
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		if isSelf(path, self) {
			return "", fmt.Errorf("%s is backscratcher itself; set %s to the %s client", path, env, name)
		}
		return path, nil
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		path, err := exec.LookPath(filepath.Join(dir, name))
		if err != nil || isSelf(path, self) {
			continue
		}
		return path, nil
	}
	return "", fmt.Errorf("cannot find the %s client in PATH (set %s)", name, env)
}

// RunTool runs the client tool ("ssh" or "scp") with args, with stored passwords supplied through
// SSH_ASKPASS, and returns its exit code. Standard input, output and error are the wrapper's own.
// The mode follows the ssh that findTool returns (BACKSCRATCHER_SSH_PATH, otherwise PATH), for scp too.
func RunTool(tool string, args []string, stderr io.Writer) int {
	// The wrapper stands in for ssh and scp, so its own failure exits with 255 as ssh does: the one
	// exception to the exit codes of cmdline.
	fail := func(err error) int {
		fmt.Fprintf(stderr, "backscratcher %s: %v\n", tool, err)
		return 255
	}
	depth, err := nextDepth(os.Environ())
	if err != nil {
		return fail(err)
	}
	self, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	ssh, err := findTool("ssh", sshPathEnv, self)
	if err != nil {
		return fail(err)
	}
	path := ssh
	if tool == "scp" {
		if path, err = findTool("scp", scpPathEnv, self); err != nil {
			return fail(err)
		}
	}
	code, err := execTool(path, args, withDepth(Env(os.Environ(), self, Mode(ssh)), depth))
	if err != nil {
		return fail(err)
	}
	return code
}
