package remotedns

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// The paths and the user check are variables so that unit tests work on a temporary file and as
// an ordinary user.
var (
	// resolvConfPath is the file --remote-dns-configure rewrites.
	resolvConfPath = "/etc/resolv.conf"
	// stateDirs are the directories that keep the original content, tried in order: /run is
	// volatile like the change itself; the temporary directory is the fallback where /run/backscratcher
	// cannot be created.
	stateDirs = func() []string {
		return []string{"/run/backscratcher", filepath.Join(os.TempDir(), "backscratcher-remote-dns")}
	}
	geteuid = os.Geteuid
)

const maxResolvConf = 1 << 20

// resolvState is saved before /etc/resolv.conf is rewritten, so that the original content can be put back
// after this process is killed.
type resolvState struct {
	PID int `json:"pid"`
	// Start is the start time of the process (field 22 of /proc/PID/stat), so that a reused PID is not
	// taken for this process.
	Start string `json:"start,omitempty"`
	// Path is the file that was rewritten (the target of a symbolic link).
	Path string `json:"path"`
	// Digest is the SHA-256 of the content that was written. The original is restored only while
	// the file still has it.
	Digest   string `json:"digest"`
	Original []byte `json:"original"`
}

func digestOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// configureResolver rewrites the content of /etc/resolv.conf to use server and keeps the original.
//
// The file is rewritten in place, never replaced by a rename: inside a container /etc/resolv.conf is
// usually a bind mount, which cannot be renamed over, and a symbolic link (systemd-resolved, other
// tools) is followed so that its target is what changes.
func configureResolver(_ context.Context, server netip.Addr, note func(string)) (undo func(), changes []string, err error) {
	if geteuid() != 0 {
		return nil, nil, errors.New("--remote-dns-configure on Linux needs root (effective user ID 0) to rewrite /etc/resolv.conf; run backscratcher as root, or use --remote-dns-listen alone and point programs at it")
	}
	// A change left by a killed process is put back first, so the saved original is the real one.
	if _, _, err := cleanupResolver(note); err != nil {
		return nil, nil, err
	}
	path, err := filepath.EvalSymlinks(resolvConfPath)
	if err != nil {
		return nil, nil, fmt.Errorf("--remote-dns-configure: %w", err)
	}
	original, err := readLimited(path)
	if err != nil {
		return nil, nil, fmt.Errorf("--remote-dns-configure: %w", err)
	}
	content := buildResolvConf(server, original)
	st := resolvState{PID: os.Getpid(), Start: processStart(os.Getpid()), Path: path, Digest: digestOf(content), Original: original}
	stateFile, err := saveState(st)
	if err != nil {
		return nil, nil, fmt.Errorf("--remote-dns-configure: save the original %s: %w", path, err)
	}
	if err := writeInPlace(path, content); err != nil {
		writeInPlace(path, original)
		os.Remove(stateFile)
		return nil, nil, fmt.Errorf("--remote-dns-configure: rewrite %s: %w", path, err)
	}
	undo = func() { note(restoreState(st, stateFile)) }
	return undo, []string{fmt.Sprintf("%s: nameserver %s (original kept in %s)", path, server, stateFile)}, nil
}

// buildResolvConf is "nameserver <server>" plus the search, domain and options lines of the original.
func buildResolvConf(server netip.Addr, original []byte) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s: rewritten by backscratcher --remote-dns-configure (pid %d)\nnameserver %s\n", ruleComment, os.Getpid(), server)
	for _, line := range strings.Split(string(original), "\n") {
		switch f := strings.Fields(line); {
		case len(f) == 0:
		case f[0] == "search", f[0] == "domain", f[0] == "options":
			b.WriteString(strings.TrimRight(line, "\r") + "\n")
		}
	}
	return b.Bytes()
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxResolvConf+1))
	if err == nil && len(b) > maxResolvConf {
		err = fmt.Errorf("%s is larger than %d bytes", path, maxResolvConf)
	}
	return b, err
}

// writeInPlace replaces the content of an existing file through the same inode.
func writeInPlace(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// restoreState puts the original content back if the file still has what was written. The state is
// removed once the original is back or the file was changed by something else; when the file cannot be
// read or written, the state (with the original) is kept so that a later cleanup can try again. It
// returns what happened, for the log.
func restoreState(st resolvState, stateFile string) string {
	current, err := readLimited(st.Path)
	switch {
	case err != nil:
		return fmt.Sprintf("%s was not restored: %v (the original is kept in %s)", st.Path, err, stateFile)
	case digestOf(current) != st.Digest:
		os.Remove(stateFile)
		return fmt.Sprintf("%s was changed by something else since backscratcher rewrote it; left as it is", st.Path)
	}
	if err := writeInPlace(st.Path, st.Original); err != nil {
		return fmt.Sprintf("%s was not restored: %v (the original is kept in %s)", st.Path, err, stateFile)
	}
	os.Remove(stateFile)
	return fmt.Sprintf("restored %s", st.Path)
}

// processStart returns the start time of pid from /proc, or "" when it cannot be read.
func processStart(pid int) string {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return ""
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return ""
	}
	// After "pid (comm)" the fields start at the third; the start time is the twenty-second.
	fields := strings.Fields(s[i+1:])
	if len(fields) < 20 {
		return ""
	}
	return fields[19]
}

// running reports whether the process that saved st is still the same running process.
func running(st resolvState) bool {
	if st.PID <= 0 || st.PID == os.Getpid() || !proc.Alive(st.PID) {
		return false
	}
	now := processStart(st.PID)
	return st.Start == "" || now == "" || now == st.Start
}

// safeDir reports whether dir is a real directory owned by the current user that others cannot write to.
// The state decides what is written to a system file as root, so a directory that another user could
// have prepared is not used.
func safeDir(dir string) bool {
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() || fi.Mode().Perm()&0o022 != 0 {
		return false
	}
	sys, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(sys.Uid) == os.Geteuid()
}

func saveState(st resolvState) (string, error) {
	data, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	var last error
	for _, dir := range stateDirs() {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			last = err
			continue
		}
		if !safeDir(dir) {
			last = fmt.Errorf("%s is not a private directory", dir)
			continue
		}
		file := filepath.Join(dir, "resolv-"+strconv.Itoa(st.PID)+".json")
		if err := os.WriteFile(file, data, 0o600); err != nil {
			last = err
			continue
		}
		return file, nil
	}
	return "", last
}

// cleanupResolver restores every change whose process is gone. A change of a running process is
// returned in left. A saved change that cannot be read is reported as an error after the others.
func cleanupResolver(note func(string)) (changes []string, left []keptRule, err error) {
	var bad []error
	for _, dir := range stateDirs() {
		if !safeDir(dir) {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(dir, "resolv-*.json"))
		for _, file := range files {
			b, rerr := os.ReadFile(file)
			var st resolvState
			if rerr == nil {
				rerr = json.Unmarshal(b, &st)
			}
			if rerr != nil || st.Path == "" || len(st.Digest) != sha256.Size*2 {
				if !errors.Is(rerr, fs.ErrNotExist) {
					bad = append(bad, fmt.Errorf("%s: unusable saved state", file))
				}
				continue
			}
			if running(st) {
				left = append(left, keptRule{Name: file, PID: uint32(st.PID)})
				continue
			}
			msg := restoreState(st, file)
			changes = append(changes, msg)
			note(msg)
		}
	}
	return changes, left, errors.Join(bad...)
}
