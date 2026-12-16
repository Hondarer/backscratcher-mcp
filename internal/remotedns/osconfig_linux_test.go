package remotedns

import (
	"bytes"

	"context"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeResolv points the code at a temporary resolv.conf (optionally behind a symbolic link) and a
// temporary state directory, and lets it run as root.
func fakeResolv(t *testing.T, content string, link bool) (path, state string) {
	t.Helper()
	dir := t.TempDir()
	real := filepath.Join(dir, "real-resolv.conf")
	if err := os.WriteFile(real, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	path = real
	if link {
		path = filepath.Join(dir, "resolv.conf")
		if err := os.Symlink("real-resolv.conf", path); err != nil {
			t.Fatal(err)
		}
	}
	state = filepath.Join(dir, "state")
	oldPath, oldDirs, oldUID := resolvConfPath, stateDirs, geteuid
	resolvConfPath, stateDirs, geteuid = path, func() []string { return []string{state} }, func() int { return 0 }
	t.Cleanup(func() { resolvConfPath, stateDirs, geteuid = oldPath, oldDirs, oldUID })
	return real, state
}

func readString(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const sampleResolv = "# generated\nnameserver 10.0.0.2\nsearch corp.example example.com\noptions ndots:2 timeout:1\nnameserver 10.0.0.3\n"

var loopback = netip.MustParseAddr("127.0.0.1")

func TestConfigureNeedsRoot(t *testing.T) {
	fakeResolv(t, sampleResolv, false)
	geteuid = func() int { return 1000 }
	if _, _, err := configureResolver(context.Background(), loopback, func(string) {}); err == nil || !strings.Contains(err.Error(), "needs root") {
		t.Fatalf("err = %v", err)
	}
}

func TestConfigureRewritesInPlaceAndRestores(t *testing.T) {
	for _, link := range []bool{false, true} {
		real, state := fakeResolv(t, sampleResolv, link)
		before, err := os.Stat(real)
		if err != nil {
			t.Fatal(err)
		}
		var notes []string
		undo, changes, err := configureResolver(context.Background(), loopback, func(s string) { notes = append(notes, s) })
		if err != nil {
			t.Fatal(err)
		}
		got := readString(t, real)
		for _, want := range []string{"nameserver 127.0.0.1\n", "search corp.example example.com\n", "options ndots:2 timeout:1\n"} {
			if !strings.Contains(got, want) {
				t.Errorf("link=%v: rewritten content lacks %q: %q", link, want, got)
			}
		}
		if strings.Contains(got, "10.0.0.2") || strings.Contains(got, "10.0.0.3") {
			t.Errorf("link=%v: old nameservers kept: %q", link, got)
		}
		if after, _ := os.Stat(real); !os.SameFile(before, after) {
			t.Errorf("link=%v: the file was replaced instead of rewritten", link)
		}
		if len(changes) != 1 || !strings.Contains(changes[0], real) {
			t.Errorf("link=%v: changes = %q", link, changes)
		}
		if files, _ := filepath.Glob(filepath.Join(state, "resolv-*.json")); len(files) != 1 {
			t.Errorf("link=%v: state files = %v", link, files)
		}
		undo()
		if got := readString(t, real); got != sampleResolv {
			t.Errorf("link=%v: restored content = %q", link, got)
		}
		if files, _ := filepath.Glob(filepath.Join(state, "resolv-*.json")); len(files) != 0 {
			t.Errorf("link=%v: state left: %v", link, files)
		}
		if len(notes) != 1 || !strings.HasPrefix(notes[0], "restored") {
			t.Errorf("link=%v: notes = %q", link, notes)
		}
	}
}

// Something else rewrote the file while backscratcher ran: it is not overwritten.
func TestRestoreLeavesChangedFile(t *testing.T) {
	real, state := fakeResolv(t, sampleResolv, false)
	var notes []string
	undo, _, err := configureResolver(context.Background(), loopback, func(s string) { notes = append(notes, s) })
	if err != nil {
		t.Fatal(err)
	}
	const other = "nameserver 192.0.2.1\n"
	if err := os.WriteFile(real, []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}
	undo()
	if got := readString(t, real); got != other {
		t.Fatalf("content = %q", got)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "changed by something else") {
		t.Errorf("notes = %q", notes)
	}
	if files, _ := filepath.Glob(filepath.Join(state, "resolv-*.json")); len(files) != 0 {
		t.Errorf("state left: %v", files)
	}
}

// deadPID is the PID of a process that has exited.
func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip("true unavailable: " + err.Error())
	}
	return cmd.Process.Pid
}

// A change left by a process that was killed is put back at the next start and by cleanup; a change
// of a running process is not touched.
func TestCleanupStaleChanges(t *testing.T) {
	real, state := fakeResolv(t, sampleResolv, false)
	written := buildResolvConf(loopback, []byte(sampleResolv))
	if err := os.WriteFile(real, written, 0o644); err != nil {
		t.Fatal(err)
	}
	stale := resolvState{PID: deadPID(t), Path: real, Digest: digestOf(written), Original: []byte(sampleResolv)}
	staleFile, err := saveState(stale)
	if err != nil {
		t.Fatal(err)
	}
	live := resolvState{PID: os.Getppid(), Path: real, Digest: digestOf(written), Original: []byte("x\n")}
	liveFile, err := saveState(live)
	if err != nil {
		t.Fatal(err)
	}
	var notes []string
	changes, left, err := cleanupResolver(func(s string) { notes = append(notes, s) })
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || len(left) != 1 || left[0].PID != uint32(os.Getppid()) || left[0].Name != liveFile {
		t.Fatalf("changes = %q, left = %+v", changes, left)
	}
	if got := readString(t, real); got != sampleResolv {
		t.Errorf("content = %q", got)
	}
	if _, err := os.Stat(staleFile); !os.IsNotExist(err) {
		t.Errorf("stale state remains: %v", err)
	}
	if _, err := os.Stat(liveFile); err != nil {
		t.Errorf("state of a running process removed: %v", err)
	}
	if len(notes) != 1 {
		t.Errorf("notes = %q", notes)
	}
	if changes, left, err = cleanupResolver(func(string) {}); err != nil || len(changes) != 0 || len(left) != 1 {
		t.Errorf("second cleanup: %q %+v %v", changes, left, err)
	}
	_ = state
}

// configureResolver restores a stale change before it saves the original, so the saved content is
// the real one.
func TestConfigureCleansStaleFirst(t *testing.T) {
	real, _ := fakeResolv(t, sampleResolv, false)
	written := buildResolvConf(loopback, []byte(sampleResolv))
	os.WriteFile(real, written, 0o644)
	if _, err := saveState(resolvState{PID: deadPID(t), Path: real, Digest: digestOf(written), Original: []byte(sampleResolv)}); err != nil {
		t.Fatal(err)
	}
	undo, _, err := configureResolver(context.Background(), netip.MustParseAddr("127.0.0.53"), func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got := readString(t, real); !strings.Contains(got, "nameserver 127.0.0.53\n") || !strings.Contains(got, "search corp.example") {
		t.Errorf("content = %q", got)
	}
	undo()
	if got := readString(t, real); got != sampleResolv {
		t.Errorf("restored = %q", got)
	}
}

// A state directory that others can write to is not trusted.
func TestStateDirMustBePrivate(t *testing.T) {
	_, state := fakeResolv(t, sampleResolv, false)
	if err := os.Mkdir(state, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(state, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := saveState(resolvState{PID: 1}); err == nil {
		t.Fatal("saved the state in a directory that others can write to")
	}
	if _, _, err := configureResolver(context.Background(), loopback, func(string) {}); err == nil {
		t.Fatal("configured without a place for the original")
	}
}

func TestConfigureTargetNeedsPort53(t *testing.T) {
	fakeResolv(t, sampleResolv, false)
	tg, err := NewTarget(context.Background(), TargetOptions{Listen: "127.0.0.1:0", Configure: true, Require: false, Library: filepath.Join(t.TempDir(), "none.so")})
	if err == nil {
		tg.Close()
		t.Fatal("accepted --remote-dns-configure with a listen port other than 53")
	}
	if !strings.Contains(err.Error(), "port 53") {
		t.Errorf("err = %v", err)
	}
}

func TestRunCleanup(t *testing.T) {
	fakeResolv(t, sampleResolv, false)
	var out, errOut bytes.Buffer
	if code := runCleanup(cmdline.IO{Stdout: &out, Stderr: &errOut}); code != cmdline.ExitOK || !strings.Contains(out.String(), "nothing to clean up") {
		t.Fatalf("code %d, out %q, err %q", code, out.String(), errOut.String())
	}
	geteuid = func() int { return 1000 }
	out.Reset()
	if code := runCleanup(cmdline.IO{Stdout: &out, Stderr: &errOut}); code != cmdline.ExitFailure || !strings.Contains(errOut.String(), "needs root") {
		t.Fatalf("code %d, err %q", code, errOut.String())
	}
}
