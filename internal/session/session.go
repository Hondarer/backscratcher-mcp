// Package session keeps a bridge to a target running on this machine for agents that cannot
// register MCP servers. backscratcher session start runs the bridge (package bridge) and serves
// MCP on a Unix domain socket; backscratcher call and backscratcher tools (package cli) connect to it
// once per command. backscratcher session logs prints the log a detached session leaves behind.
//
// The socket lives in a directory that only the current user can use. The first line a client
// sends selects the protocol: a control request ({"backscratcher_session":"status"} or "stop")
// gets one JSON line back; the control request "approve" keeps the connection open for questions and
// answers (see approve.go for the format); anything else is the start of an MCP session.
package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

const (
	// EnvName selects the session when a command has no --session.
	EnvName = "BACKSCRATCHER_SESSION"
	// EnvDir overrides the directory that holds the sockets.
	EnvDir = "BACKSCRATCHER_SESSION_DIR"
	// DefaultName is the session name when neither an option nor EnvName gives one.
	DefaultName = "default"

	// envChild marks the process that session start --detach starts in the background.
	envChild = "BACKSCRATCHER_SESSION_CHILD"
	// controlKey is the field of a control request.
	controlKey = "backscratcher_session"
	// maxSocketPath is the shortest limit on the path of a Unix domain socket (macOS: 104 bytes
	// including the terminating NUL; Linux and Windows allow 108).
	maxSocketPath = 103
)

var validName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// State describes a running session (session status, session list, session start --detach).
type State struct {
	Name                string    `json:"name"`
	State               string    `json:"state"` // connecting, ready or reconnecting (--reconnect)
	PID                 int       `json:"pid"`
	Started             time.Time `json:"started"`
	Mode                string    `json:"mode"`    // foreground or detached
	Confirm             string    `json:"confirm"` // terminal: asks in the terminal; approve: a detached session holds the question for session approve; refuse: refuses tools needing confirmation
	Version             string    `json:"version"`
	EnvironmentRecovery string    `json:"environment_recovery,omitempty"`
	RemoteVersion       string    `json:"remote_version,omitempty"`
	Command             []string  `json:"command"`
	Socket              string    `json:"socket"`
	Log                 string    `json:"log,omitempty"` // absolute path of a detached session's log; omitted in the foreground
	Clients             int       `json:"clients"`
	IdleTimeout         string    `json:"idle_timeout,omitempty"`
	// Compression is the state of channel compression; omitted until the session is ready.
	Compression *channel.CompressionStatus `json:"compression,omitempty"`
}

// Name returns the session name given by an option, EnvName, or DefaultName, in that order.
func Name(option string) string {
	if option != "" {
		return option
	}
	if v := os.Getenv(EnvName); v != "" {
		return v
	}
	return DefaultName
}

func checkName(name string) error {
	if !validName.MatchString(name) || name == "." || name == ".." {
		return fmt.Errorf("invalid session name %q: use 1 to 32 letters, digits, '.', '_' or '-'", name)
	}
	return nil
}

// Dir returns the default directory of the session sockets, creating it for the current user only.
// A session whose socket path would be too long there uses the fallback directory instead (see dirFor).
func Dir() (string, error) {
	if d := os.Getenv(EnvDir); d != "" {
		return d, ownerdir.Ensure(d)
	}
	return defaultDir()
}

// dirFor returns the directory that holds the files of the named session. EnvDir is used as it
// is. Otherwise it is the default directory, unless the socket path there exceeds maxSocketPath
// and a fallback directory exists on this OS (fallbackDir); then it is the fallback directory.
// The choice depends only on the name, the environment and the user, so that every command
// reaches the same directory. A path that is still too long is reported by paths.
func dirFor(name string) (string, error) {
	dir, err := Dir()
	if err != nil || os.Getenv(EnvDir) != "" {
		return dir, err
	}
	if len(filepath.Join(dir, name+".sock")) <= maxSocketPath {
		return dir, nil
	}
	alt, ok := fallbackDir()
	if !ok || alt == dir {
		return dir, nil
	}
	for _, d := range []string{filepath.Dir(alt), alt} {
		if err := ownerdir.Ensure(d); err != nil {
			return "", err
		}
	}
	return alt, nil
}

// paths returns the socket, state and log paths of a session.
func paths(name string) (sock, state, logFile string, err error) {
	if err := checkName(name); err != nil {
		return "", "", "", err
	}
	dir, err := dirFor(name)
	if err != nil {
		return "", "", "", fmt.Errorf("session directory: %w", err)
	}
	sock = filepath.Join(dir, name+".sock")
	if len(sock) > maxSocketPath {
		return "", "", "", fmt.Errorf("socket path %s is too long for a Unix domain socket; set %s to a shorter directory", sock, EnvDir)
	}
	return sock, filepath.Join(dir, name+".json"), filepath.Join(dir, name+".log"), nil
}

// sessionLog is the path of a detached session's log. previous selects the one generation that
// session start --detach keeps (NAME.log.1).
func sessionLog(name string, previous bool) (string, error) {
	_, _, path, err := paths(name)
	if err != nil {
		return "", err
	}
	if previous {
		path += ".1"
	}
	return path, nil
}

// Dial connects to the socket of the named session.
func Dial(name string) (net.Conn, error) {
	sock, _, _, err := paths(name)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialTimeout("unix", sock, 5*time.Second)
	if err != nil {
		return nil, &NotRunningError{Name: name}
	}
	return conn, nil
}

// NotRunningError reports that no session with the name accepts connections.
type NotRunningError struct{ Name string }

func (e *NotRunningError) Error() string {
	msg := fmt.Sprintf("no session %q is running; start one with: backscratcher session start --session %s --detach -- COMMAND...", e.Name, e.Name)
	// The log stays after the session ends. Name the command that prints it, without its contents.
	if path, err := sessionLog(e.Name, false); err == nil {
		if _, err := os.Lstat(path); err == nil {
			msg += fmt.Sprintf("; the last detached session left a log: backscratcher session logs --session %s", e.Name)
		}
	}
	return msg
}

// control sends a control request to the named session and decodes its one-line answer.
func control(name, op string, out any) error {
	conn, err := Dial(name)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	req, _ := json.Marshal(map[string]string{controlKey: op})
	if _, err := conn.Write(append(req, '\n')); err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("session %q: %w", name, err)
	}
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(line, &e) == nil && e.Error != "" {
		return errors.New(e.Error)
	}
	return json.Unmarshal(line, out)
}

// Status returns the state of the named session.
func Status(name string) (State, error) {
	var st State
	err := control(name, "status", &st)
	return st, err
}

// list returns the states of the running sessions in the default directory and, when it
// exists, in the fallback directory that long session names use.
func list() ([]State, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	dirs := []string{dir}
	if os.Getenv(EnvDir) == "" {
		// The fallback directory is not created here, and one that another user owns is skipped.
		if alt, ok := fallbackDir(); ok && alt != dir && ownerdir.Verify(alt) == nil {
			dirs = append(dirs, alt)
		}
	}
	var out []State
	seen := map[string]bool{}
	for i, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			if i == 0 {
				return nil, err
			}
			continue
		}
		for _, e := range entries {
			name, ok := strings.CutSuffix(e.Name(), ".sock")
			if !ok || checkName(name) != nil || seen[name] {
				continue
			}
			seen[name] = true
			if st, err := Status(name); err == nil {
				out = append(out, st)
			}
		}
	}
	slices.SortFunc(out, func(a, b State) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// stop asks the named session to end and waits until its socket stops accepting connections
// and its process has exited. The PID comes from the status taken before the request. Without
// a PID (or when the session runs in this process), it waits for the socket only.
func stop(name string, timeout time.Duration) error {
	var watch processWatch
	if st, err := Status(name); err == nil && st.PID > 0 && st.PID != os.Getpid() {
		watch = watchProcess(st.PID)
		defer watch.close()
	}
	var ack map[string]any
	if err := control(name, "stop", &ack); err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := Dial(name)
		if err != nil {
			if watch == nil || watch.waitExit(deadline) {
				return nil
			}
			break
		}
		conn.Close()
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("session %q did not stop within %s", name, timeout)
}

// processWatch waits for a session process to exit (watchProcess).
type processWatch interface {
	// waitExit waits until the process has exited or deadline has passed, and reports whether
	// it has exited.
	waitExit(deadline time.Time) bool
	close()
}

// writeJSONLine writes v as one line of JSON without HTML escaping.
func writeJSONLine(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
