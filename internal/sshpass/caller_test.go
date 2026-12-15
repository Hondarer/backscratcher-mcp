package sshpass

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestParseProcargs2(t *testing.T) {
	path := "/usr/bin/ssh"
	cases := []struct {
		name string
		buf  []byte
		want string
		fail bool
	}{
		{name: "path", buf: append([]byte{1, 0, 0, 0}, append([]byte(path), 0)...), want: path},
		{name: "padding", buf: append([]byte{2, 0, 0, 0, 0, 0, 0, 0}, append([]byte(path), 0)...), want: path},
		{name: "stops at nul", buf: append(append([]byte{1, 0, 0, 0}, []byte(path)...), 0, 'a', 0), want: path},
		{name: "short", buf: []byte{1, 2, 3}, fail: true},
		{name: "only nuls", buf: []byte{1, 0, 0, 0, 0, 0}, fail: true},
		{name: "no nul", buf: append([]byte{1, 0, 0, 0}, []byte(path)...), fail: true},
	}
	for _, c := range cases {
		got, err := parseProcargs2(c.buf)
		if c.fail {
			if err == nil {
				t.Errorf("%s: got %q", c.name, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestVerifySSHCallerName(t *testing.T) {
	prevLook := lookupCallerExe
	prevWin := sshBasenameWindows
	t.Cleanup(func() {
		lookupCallerExe = prevLook
		sshBasenameWindows = prevWin
	})
	set := func(path string, readErr error) {
		t.Helper()
		lookupCallerExe = func(int) (string, error) { return path, readErr }
	}
	accept := func(path string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		set(path, nil)
		if err := verifySSHCaller(7); err != nil {
			t.Errorf("accept %s: %v", path, err)
		}
	}
	refuse := func(path, want string) {
		t.Helper()
		set(path, nil)
		err := verifySSHCaller(7)
		if err == nil || err.Error() != want {
			t.Errorf("refuse %s: got %v, want %q", path, err, want)
		}
	}

	for _, windows := range []bool{false, true} {
		sshBasenameWindows = windows
		dir := t.TempDir()
		if windows {
			accept(filepath.Join(dir, "ssh.exe"))
			accept(filepath.Join(dir, "SSH.EXE"))
			accept(filepath.Join(dir, "Ssh.ExE"))
			refuse(filepath.Join(dir, "ssh"), "caller is "+filepath.Join(dir, "ssh"))
			refuse(filepath.Join(dir, "sshd.exe"), "caller is "+filepath.Join(dir, "sshd.exe"))
		} else {
			accept(filepath.Join(dir, "ssh"))
			refuse(filepath.Join(dir, "SSH"), "caller is "+filepath.Join(dir, "SSH"))
			refuse(filepath.Join(dir, "ssh.exe"), "caller is "+filepath.Join(dir, "ssh.exe"))
			refuse(filepath.Join(dir, "sshd"), "caller is "+filepath.Join(dir, "sshd"))
		}
		refuse("/usr/bin/foo", "caller is /usr/bin/foo")
	}

	sshBasenameWindows = false
	set("", errors.New("no such process"))
	if err := verifySSHCaller(7); err == nil || err.Error() != "cannot read the caller's executable: no such process" {
		t.Errorf("lookup error: %v", err)
	}
	set("", nil)
	if err := verifySSHCaller(7); err == nil || err.Error() != "cannot read the caller's executable: empty path" {
		t.Errorf("empty path: %v", err)
	}
	missing := filepath.Join(t.TempDir(), "ssh")
	set(missing, nil)
	if err := verifySSHCaller(7); err == nil || !strings.HasPrefix(err.Error(), "cannot compare the caller with backscratcher: ") {
		t.Errorf("missing file: %v", err)
	}
}

// A second name for this program is still this program, so the password is not sent to it.
func TestVerifySSHCallerSameFile(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	prevLook := lookupCallerExe
	prevWin := sshBasenameWindows
	t.Cleanup(func() {
		lookupCallerExe = prevLook
		sshBasenameWindows = prevWin
	})
	for _, c := range []struct {
		windows bool
		name    string
	}{
		{false, "ssh"},
		{true, "ssh.exe"},
	} {
		sshBasenameWindows = c.windows
		link := linkToSelf(t, self, c.name)
		lookupCallerExe = func(int) (string, error) { return link, nil }
		err := verifySSHCaller(1)
		if err == nil || err.Error() != "caller is backscratcher itself" {
			t.Errorf("hardlink %s: %v", c.name, err)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	sshBasenameWindows = false
	sym := filepath.Join(t.TempDir(), "ssh")
	if err := os.Symlink(self, sym); err != nil {
		t.Fatal(err)
	}
	lookupCallerExe = func(int) (string, error) { return sym, nil }
	if err := verifySSHCaller(1); err == nil || err.Error() != "caller is backscratcher itself" {
		t.Errorf("symlink: %v", err)
	}
}

func linkToSelf(t *testing.T, self, name string) string {
	t.Helper()
	link := func(dir string) (string, error) {
		dst := filepath.Join(dir, name)
		if err := os.Link(self, dst); err != nil {
			return "", err
		}
		return dst, nil
	}
	if dst, err := link(t.TempDir()); err == nil {
		return dst
	}
	dir, err1 := os.MkdirTemp(filepath.Dir(self), "caller-link-")
	if err1 != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("hardlink: %v", err1)
		}
		t.Fatalf("mkdir beside %s: %v", self, err1)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	dst, err := link(dir)
	if err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("hardlink: %v", err)
		}
		t.Fatalf("hardlink of %s: %v", self, err)
	}
	return dst
}

// A process that is not running cannot be shown to be ssh.
func TestVerifySSHCallerUnknownProcess(t *testing.T) {
	prev := lookupCallerExe
	lookupCallerExe = callerExe
	t.Cleanup(func() { lookupCallerExe = prev })
	var last error
	for pid := 1 << 30; pid < (1<<30)+32; pid++ {
		last = verifySSHCaller(pid)
		if last != nil && strings.HasPrefix(last.Error(), "cannot read the caller's executable:") {
			return
		}
	}
	t.Fatalf("high pids were readable: %v", last)
}

func TestServeDoesNotSendWhenTheCallerIsNotSSH(t *testing.T) {
	const (
		pw     = "stored-secret-9f3a"
		reason = "caller is /usr/bin/python3"
	)
	wantErr := "backscratcher askpass: the caller is not ssh (" + reason + "), so the stored password is not sent\n"
	prevCheck := checkCaller
	prevStop := stopCaller
	prevPrompt := promptLine
	t.Cleanup(func() {
		checkCaller = prevCheck
		stopCaller = prevStop
		promptLine = prevPrompt
	})

	serveStored := func(t *testing.T, prompt string) (dir string, out, errb bytes.Buffer, code int, stopped *int) {
		t.Helper()
		dir = storeDir(t)
		t.Setenv(dirEnv, dir)
		t.Setenv(markerEnv, ModeModern)
		if err := Set("alice@hop1", pw); err != nil {
			t.Fatal(err)
		}
		markRejected("alice@hop1")
		stopped = new(int)
		var checked int
		checkCaller = func(pid int) error {
			checked = pid
			return errors.New(reason)
		}
		stopCaller = func(int) bool {
			*stopped++
			return true
		}
		before := dirEntries(t, dir)
		var stdout, stderr bytes.Buffer
		ran, code := Serve([]string{"backscratcher", prompt}, &stdout, &stderr)
		if !ran {
			t.Fatalf("Serve did not run")
		}
		if checked != callerProcessID() {
			t.Errorf("checked pid %d, want %d", checked, callerProcessID())
		}
		if !slices.Equal(before, dirEntries(t, dir)) {
			t.Errorf("password directory changed: %v -> %v", before, dirEntries(t, dir))
		}
		if !Rejected("alice@hop1") {
			t.Error("rejected mark changed")
		}
		for _, name := range dirEntries(t, dir) {
			if strings.HasPrefix(name, statePrefix+"askpass-") {
				t.Errorf("first-use record %s was created", name)
			}
		}
		if strings.Contains(stdout.String(), pw) || strings.Contains(stderr.String(), pw) {
			t.Errorf("password leaked: stdout %q stderr %q", stdout.String(), stderr.String())
		}
		return dir, stdout, stderr, code, stopped
	}

	t.Run("next helper", func(t *testing.T) {
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		next := filepath.Join(t.TempDir(), filepath.Base(self))
		b, err := os.ReadFile(self)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(next, b, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv(nextEnv, next)
		t.Setenv(helperEnv, "1")
		promptLine = func(string, bool) (string, bool, error) {
			t.Error("promptLine called")
			return "", false, nil
		}
		_, out, errb, code, stopped := serveStored(t, "alice@hop1's password: ")
		if code != 3 || out.String() != "from next: alice@hop1's password: \n" {
			t.Errorf("Serve = %d %q; want the previous helper", code, out.String())
		}
		if errb.String() != wantErr {
			t.Errorf("stderr = %q, want %q", errb.String(), wantErr)
		}
		if *stopped != 0 {
			t.Errorf("stopSSH called %d times", *stopped)
		}
	})

	t.Run("terminal", func(t *testing.T) {
		t.Setenv(nextEnv, "")
		promptLine = func(got string, echo bool) (string, bool, error) {
			if got != "alice@hop1's password: " || echo {
				t.Errorf("promptLine(%q, %v)", got, echo)
			}
			return "typed-by-user", true, nil
		}
		_, out, errb, code, stopped := serveStored(t, "alice@hop1's password: ")
		if code != 0 || out.String() != "typed-by-user\n" {
			t.Errorf("Serve = %d %q; want the typed line", code, out.String())
		}
		if errb.String() != wantErr {
			t.Errorf("stderr = %q, want %q", errb.String(), wantErr)
		}
		if *stopped != 0 {
			t.Errorf("stopSSH called %d times", *stopped)
		}
	})

	t.Run("nobody to ask", func(t *testing.T) {
		t.Setenv(nextEnv, "")
		promptLine = func(string, bool) (string, bool, error) { return "", false, nil }
		_, out, errb, code, stopped := serveStored(t, "alice@hop1's password: ")
		if code != 1 || out.Len() != 0 {
			t.Errorf("Serve = %d %q; want failure without a password", code, out.String())
		}
		if errb.String() != wantErr {
			t.Errorf("stderr = %q, want %q", errb.String(), wantErr)
		}
		if *stopped != 0 {
			t.Errorf("stopSSH called %d times", *stopped)
		}
	})

	t.Run("no stored password", func(t *testing.T) {
		t.Setenv(nextEnv, "")
		var calls int
		// serveStored installs the failing check. Replace it after setup by running the prompt
		// for a key that is not stored, and count calls around that prompt only.
		promptLine = func(string, bool) (string, bool, error) { return "other", true, nil }
		dir := storeDir(t)
		t.Setenv(dirEnv, dir)
		t.Setenv(markerEnv, ModeModern)
		if err := Set("alice@hop1", pw); err != nil {
			t.Fatal(err)
		}
		markRejected("alice@hop1")
		before := dirEntries(t, dir)
		checkCaller = func(int) error {
			calls++
			return errors.New(reason)
		}
		var stopped int
		stopCaller = func(int) bool {
			stopped++
			return true
		}
		var out, errb bytes.Buffer
		ran, code := Serve([]string{"backscratcher", "bob@other's password: "}, &out, &errb)
		if !ran || code != 0 || out.String() != "other\n" || errb.Len() != 0 {
			t.Errorf("Serve = %v %d %q %q", ran, code, out.String(), errb.String())
		}
		if calls != 0 || stopped != 0 {
			t.Errorf("checkCaller calls = %d, stopSSH calls = %d", calls, stopped)
		}
		if !slices.Equal(before, dirEntries(t, dir)) || !Rejected("alice@hop1") {
			t.Errorf("state changed: %v rejected %v", dirEntries(t, dir), Rejected("alice@hop1"))
		}
	})
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(ents))
	for _, e := range ents {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	return names
}
