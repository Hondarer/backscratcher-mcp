// Package testutil holds helpers shared by tests across packages. It must not import packages
// whose internal tests use it.
package testutil

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

// LinkDir makes link point to the directory target: a symbolic link, or on Windows a junction,
// which needs no privilege.
func LinkDir(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink /J: %v: %s", err, out)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// Main runs the tests of a package (with RunIsolated) whose tests start exec_sudo or capture the
// session environment: the test binary then also acts as the sudo -A askpass helper and as the
// capture helper of package sessionenv, as backscratcher does.
func Main(m *testing.M) {
	if ran, code := askpass.Serve(); ran {
		os.Exit(code)
	}
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	os.Exit(RunIsolated(m))
}

// RunIsolated runs the tests with the default locations of the local audit log of bridge and session
// (audit.DefaultLocalFile) in a temporary directory, so that tests, and the processes they start, do
// not write to the user's own log. It sets XDG_STATE_HOME and LOCALAPPDATA, and HOME on macOS, where
// the default is below the home directory.
func RunIsolated(m *testing.M) int {
	dir, err := os.MkdirTemp("", "bs-test-state")
	if err != nil {
		return m.Run()
	}
	defer os.RemoveAll(dir)
	keepGoCaches()
	os.Setenv("XDG_STATE_HOME", dir)
	os.Setenv("LOCALAPPDATA", dir)
	if runtime.GOOS == "darwin" {
		os.Setenv("HOME", dir)
	}
	return m.Run()
}

// keepGoCaches fixes the build and module caches of the go command at their present locations. Their
// defaults are below LOCALAPPDATA on Windows and HOME on macOS, so that moving these would make every
// go build of a test download the modules and build all packages again. Without a go command, no test
// builds anything.
func keepGoCaches() {
	names := []string{"GOCACHE", "GOMODCACHE"}
	if !slices.ContainsFunc(names, func(name string) bool { return os.Getenv(name) == "" }) {
		return
	}
	out, err := exec.Command("go", append([]string{"env", "-json"}, names...)...).Output()
	if err != nil {
		return
	}
	var dirs map[string]string
	if json.Unmarshal(out, &dirs) != nil {
		return
	}
	for name, dir := range dirs {
		if dir != "" {
			os.Setenv(name, dir)
		}
	}
}

// Connect serves srv over in-memory transports and returns a connected client session that is
// closed when the test ends.
func Connect(t *testing.T, srv *mcp.Server, copts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, copts).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cs.Close()
		ss.Wait()
	})
	return cs
}

// Text returns the first text content of a tool result.
func Text(res *mcp.CallToolResult) string {
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}

// Call calls a tool, fails the test on an error result, and decodes the structured output.
func Call[T any](t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) T {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s returned error: %v", name, Text(res))
	}
	var out T
	b, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// CallErr calls a tool, checks that it fails and returns the error text.
func CallErr(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatalf("%s %v should fail", name, args)
	}
	return Text(res)
}

// ToolNames lists the session's tools in the order the server returns them.
func ToolNames(t *testing.T, cs *mcp.ClientSession) []string {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	return names
}

// ToolSet returns the session's tool names as a set.
func ToolSet(t *testing.T, cs *mcp.ClientSession) map[string]bool {
	t.Helper()
	set := map[string]bool{}
	for _, n := range ToolNames(t, cs) {
		set[n] = true
	}
	return set
}

// FreePort returns a loopback TCP port that was free a moment ago; nothing listens on it.
func FreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// NoNames makes every DNS lookup of the test end with "no such host". A server in the test answers
// the queries, so the result does not depend on the DNS of the machine or on how fast it answers.
// It returns the number of the queries so far.
func NoNames(t *testing.T) *atomic.Int32 {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	queries := new(atomic.Int32)
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 12 {
				continue
			}
			queries.Add(1)
			// The query itself with the response bit and RCODE 3 (NXDOMAIN).
			buf[2] |= 0x80
			buf[3] = buf[3]&0xf0 | 3
			pc.WriteTo(buf[:n], from)
		}
	}()
	orig := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "udp4", pc.LocalAddr().String())
	}}
	t.Cleanup(func() { net.DefaultResolver = orig })
	return queries
}

// ReadAuditLog reads all daily files for base in date order. The file created
// when the logger opens can be empty if the first write is after midnight.
func ReadAuditLog(t *testing.T, base string) string {
	t.Helper()
	dir, name := filepath.Dir(base), filepath.Base(base)
	ext := filepath.Ext(name)
	prefix := strings.TrimSuffix(name, ext) + "-"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	found := false
	for _, entry := range entries {
		rest, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || entry.IsDir() {
			continue
		}
		day, ok := strings.CutSuffix(rest, ext)
		if !ok {
			continue
		}
		if _, err := time.Parse(time.DateOnly, day); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		found = true
		log.Write(b)
	}
	if !found {
		t.Fatalf("no daily audit files for %s", base)
	}
	return log.String()
}

// ParseAuditLog decodes each JSON line as a separate audit record.
func ParseAuditLog(t *testing.T, log string) []map[string]any {
	t.Helper()
	var records []map[string]any
	for line := range strings.Lines(log) {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("invalid audit record %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

// WaitFor polls cond every 5ms until it holds, failing the test with msg after timeout.
func WaitFor(t *testing.T, timeout time.Duration, msg string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s (condition not met within %s)", msg, timeout)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// GlanceTools returns the tool names in the "Tools at a glance" table of the overview help topic
// (internal/tools/help/overview.md); dir is the path of internal/tools/help from the test's package.
func GlanceTools(t *testing.T, dir string) map[string]bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "overview.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	_, table, ok := strings.Cut(text, "\n## Tools at a glance\n")
	if !ok {
		t.Fatal(`overview.md has no "Tools at a glance" section`)
	}
	table, _, _ = strings.Cut(table, "\n## ")
	names := map[string]bool{}
	for _, line := range strings.Split(table, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		for _, field := range strings.Split(cells[len(cells)-2], "`") {
			if strings.Contains(field, "_") && !strings.ContainsAny(field, " ,") {
				names[field] = true
			}
		}
	}
	return names
}
