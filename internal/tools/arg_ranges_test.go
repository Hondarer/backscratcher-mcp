package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// rangeCase is one numeric argument: call runs its tool with the argument set to v.
type rangeCase struct {
	arg     string // the argument, as the error names it
	limit   int    // its cap, in the unit of the argument
	setting string // "" for a fixed cap, else the text in parentheses after the cap
	call    func(t *testing.T, d *Deps, v int) error
}

func isRangeError(err error) bool {
	return err != nil && (strings.Contains(err.Error(), " must be at most ") || strings.Contains(err.Error(), " must not be negative"))
}

// checkRange runs the rules of every argument: the cap and 0 are accepted (the call may still fail
// for other reasons, but not with a range error), cap+1 and -1 are input errors with the stated
// message.
func checkRange(t *testing.T, d *Deps, c rangeCase) {
	t.Helper()
	for _, v := range []int{0, c.limit} {
		if err := c.call(t, d, v); isRangeError(err) {
			t.Errorf("%s %d: %v", c.arg, v, err)
		}
	}
	setting := ""
	if c.setting != "" {
		setting = " (" + c.setting + ")"
	}
	want := fmt.Sprintf("%s must be at most %d%s: %d", c.arg, c.limit, setting, c.limit+1)
	if err := c.call(t, d, c.limit+1); err == nil || err.Error() != want {
		t.Errorf("%s %d: error %v, want %q", c.arg, c.limit+1, err, want)
	}
	want = c.arg + " must not be negative: -1"
	if err := c.call(t, d, -1); err == nil || err.Error() != want {
		t.Errorf("%s -1: error %v, want %q", c.arg, err, want)
	}
}

func quickArgv() []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/d", "/c", "exit", "0"}
	}
	return []string{"sh", "-c", "exit 0"}
}

// TestTimeArgumentRanges covers the table of time arguments: each is capped by --max-timeout, in its
// own unit.
func TestTimeArgumentRanges(t *testing.T) {
	d := newJobWriteDeps(t)
	dir := t.TempDir()
	maxSec := int(d.Cfg.MaxTimeout / time.Second)
	maxMs := int(d.Cfg.MaxTimeout / time.Millisecond)
	const setting = "--max-timeout"
	for _, c := range []rangeCase{
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.execRun(t.Context(), nil, CommandSpec{Argv: []string{"backscratcher-no-such-program"}, TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.execSudo(t.Context(), nil, ExecSudoInput{TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.envInit(t.Context(), nil, EnvInitInput{Command: "", TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsDu(t.Context(), nil, FsDuInput{Path: dir, TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netRequestHTTP(t.Context(), nil, NetRequestHTTPInput{URL: "x", TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logQuery(t.Context(), nil, LogQueryInput{Fields: []string{""}, TimeoutSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.jobStart(t.Context(), nil, JobStartInput{CommandSpec: CommandSpec{Argv: quickArgv(), TimeoutSec: v}})
			return err
		}},
		{"wait_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
				t.Skip("svc_control is supported on Linux and Windows only")
			}
			_, _, err := d.svcControl(t.Context(), nil, SvcControlInput{Action: "bogus", WaitSec: v})
			return err
		}},
		{"timeout_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netExchange(t.Context(), nil, NetExchangeInput{TimeoutSec: v})
			return err
		}},
		{"idle_ms", maxMs, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netExchange(t.Context(), nil, NetExchangeInput{IdleMs: v})
			return err
		}},
		{"timeout_ms", maxMs, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netCheck(t.Context(), nil, NetCheckInput{Targets: []string{"127.0.0.1:1"}, TimeoutMs: v})
			return err
		}},
		{"wait_sec", maxSec, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.jobStop(t.Context(), nil, JobStopInput{ID: "no-such-job", WaitSec: v})
			return err
		}},
		{"idle_ms", maxMs, setting, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.jobRead(t.Context(), nil, JobReadInput{ID: "no-such-job", WaitSec: 1, IdleMs: v})
			return err
		}},
		{"wait_sec", 300, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.jobRead(t.Context(), nil, JobReadInput{ID: "no-such-job", WaitSec: v})
			return err
		}},
	} {
		t.Run(c.arg, func(t *testing.T) { checkRange(t, d, c) })
	}
}

// TestTimeoutOverflowIsAnError: a value that does not fit time.Duration is above the cap, not a
// negative or zero time.
func TestTimeoutOverflowIsAnError(t *testing.T) {
	d := newJobWriteDeps(t)
	for _, v := range []int{9223372036, 9223372037, 1 << 62} {
		_, _, err := d.execRun(t.Context(), nil, CommandSpec{Argv: quickArgv(), TimeoutSec: v})
		if want := fmt.Sprintf("timeout_sec must be at most 1800 (--max-timeout): %d", v); err == nil || err.Error() != want {
			t.Errorf("timeout_sec %d: %v, want %q", v, err, want)
		}
		_, _, err = d.jobStart(t.Context(), nil, JobStartInput{CommandSpec: CommandSpec{Argv: quickArgv(), TimeoutSec: v}})
		if want := fmt.Sprintf("timeout_sec must be at most 1800 (--max-timeout): %d", v); err == nil || err.Error() != want {
			t.Errorf("job_start timeout_sec %d: %v, want %q", v, err, want)
		}
	}
	if len(d.Jobs.List()) != 0 {
		t.Errorf("a job was started: %+v", d.Jobs.List())
	}
}

// TestJobStartTimeoutOmittedIsUnlimited: an omitted or 0 timeout_sec stays unlimited, an explicit one
// is capped by --max-timeout.
func TestJobStartTimeoutOmittedIsUnlimited(t *testing.T) {
	d := newJobWriteDeps(t)
	d.Cfg.MaxTimeout = 3 * time.Second
	d.Cfg.DefaultTimeout = time.Second
	argv := []string{"sleep", "60"}
	if runtime.GOOS == "windows" {
		argv = []string{"ping", "-n", "60", "127.0.0.1"}
	}
	for _, v := range []int{0, 3} {
		if _, _, err := d.jobStart(t.Context(), nil, JobStartInput{CommandSpec: CommandSpec{Argv: argv, TimeoutSec: v}}); err != nil {
			t.Fatalf("timeout_sec %d: %v", v, err)
		}
	}
	if _, _, err := d.jobStart(t.Context(), nil, JobStartInput{CommandSpec: CommandSpec{Argv: argv, TimeoutSec: 4}}); err == nil || err.Error() != "timeout_sec must be at most 3 (--max-timeout): 4" {
		t.Errorf("above the cap: %v", err)
	}
}

// TestByteAndLineArgumentRanges covers the table of byte and line counts.
func TestByteAndLineArgumentRanges(t *testing.T) {
	d := newJobWriteDeps(t)
	out := d.Cfg.MaxOutputBytes
	dir := t.TempDir()
	text := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(text, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const mo = "--max-output"
	for _, c := range []rangeCase{
		{"max_lines", 100000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsRead(t.Context(), nil, FsReadInput{Path: text, LineStart: 1, MaxLines: v})
			return err
		}},
		{"tail_lines", 100000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsRead(t.Context(), nil, FsReadInput{Path: text, TailLines: v})
			return err
		}},
		{"max_lines", 100000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.archiveRead(t.Context(), nil, ArchiveReadInput{Path: text, MaxLines: v})
			return err
		}},
		{"max_bytes", out, mo, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsRead(t.Context(), nil, FsReadInput{Path: text, MaxBytes: v})
			return err
		}},
		{"max_bytes", out / 4 * 3, "3/4 of --max-output for base64", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsRead(t.Context(), nil, FsReadInput{Path: text, ContentEncoding: "base64", MaxBytes: v})
			return err
		}},
		{"max_bytes", out, mo, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.jobRead(t.Context(), nil, JobReadInput{ID: "no-such-job", MaxBytes: v})
			return err
		}},
		{"max_bytes", out, mo, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsDiff(t.Context(), nil, FsDiffInput{PathA: text, PathB: text, MaxBytes: v})
			return err
		}},
		{"max_bytes", out, mo, func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netRequestHTTP(t.Context(), nil, NetRequestHTTPInput{URL: "x", MaxBytes: v})
			return err
		}},
		{"max_bytes", out / 4 * 3, "3/4 of --max-output", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netExchange(t.Context(), nil, NetExchangeInput{MaxBytes: v})
			return err
		}},
		{"context_lines", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsDiff(t.Context(), nil, FsDiffInput{PathA: text, PathB: text, ContextLines: &v})
			return err
		}},
		{"max_decompressed_bytes", 64 << 20, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.archiveRead(t.Context(), nil, ArchiveReadInput{Path: text, MaxDecompressedBytes: int64(v)})
			return err
		}},
		{"tail_lines", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.archiveRead(t.Context(), nil, ArchiveReadInput{Path: text, TailLines: v})
			return err
		}},
		{"tail_lines", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: text, TailLines: v})
			return err
		}},
		{"tail_lines", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.containerLogs(t.Context(), nil, ContainerLogsInput{Container: "c", TailLines: v})
			return err
		}},
		{"max_file_bytes", 32 << 20, "multiline", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "one", Path: text, Multiline: true, MaxFileBytes: int64(v)})
			return err
		}},
		{"max_line_bytes", 1 << 20, "", func(t *testing.T, d *Deps, v int) error {
			saved := d.Cfg.MaxOutputBytes
			d.Cfg.MaxOutputBytes = 4 << 20 // half of it is above the 1 MiB cap of search_grep
			defer func() { d.Cfg.MaxOutputBytes = saved }()
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "one", Path: text, MaxLineBytes: v})
			return err
		}},
		{"max_line_bytes", out / 2, "half of --max-output", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: text, MaxLineBytes: v})
			return err
		}},
		{"max_line_bytes", out / 2, "half of --max-output", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.containerLogs(t.Context(), nil, ContainerLogsInput{Container: "c", MaxLineBytes: v})
			return err
		}},
		{"context", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "one", Path: text, Context: v})
			return err
		}},
		{"before", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "one", Path: text, Before: v})
			return err
		}},
		{"after", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "one", Path: text, After: v})
			return err
		}},
		{"before", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: text, Before: v})
			return err
		}},
		{"after", 50, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: text, After: v})
			return err
		}},
	} {
		t.Run(c.arg, func(t *testing.T) { checkRange(t, d, c) })
	}
}

// TestCountArgumentRanges covers the table of item counts.
func TestCountArgumentRanges(t *testing.T) {
	d := newJobWriteDeps(t)
	dir := t.TempDir()
	arc := filepath.Join(dir, "a.txt") // not an archive: the call fails after the range check
	if err := os.WriteFile(arc, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []rangeCase{
		{"max_entries", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsList(t.Context(), nil, FsListInput{Path: dir, MaxEntries: v})
			return err
		}},
		{"max_entries", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.archiveList(t.Context(), nil, ArchiveListInput{Path: arc, MaxEntries: v})
			return err
		}},
		{"max_results", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchFind(t.Context(), nil, SearchFindInput{Path: dir, MaxResults: v})
			return err
		}},
		{"max_files", 20000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsManifest(t.Context(), nil, FsManifestInput{Path: dir, MaxFiles: v})
			return err
		}},
		{"max_matches", 2000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "x", Path: dir, MaxMatches: v})
			return err
		}},
		{"max_matches", 2000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: arc, MaxMatches: v})
			return err
		}},
		{"max_routes", 2000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netGetConfig(t.Context(), nil, NetGetConfigInput{MaxRoutes: v})
			return err
		}},
		{"max_entries", 5000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.netListConnections(t.Context(), nil, NetListConnectionsInput{MaxEntries: v})
			return err
		}},
		{"max_entries", 2000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.logQuery(t.Context(), nil, LogQueryInput{Fields: []string{""}, MaxEntries: v})
			return err
		}},
		{"max_fds", 2000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.procInspect(t.Context(), nil, ProcInspectInput{PID: os.Getpid(), MaxFDs: v})
			return err
		}},
		{"top", 1000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.fsDu(t.Context(), nil, FsDuInput{Path: dir, Top: v})
			return err
		}},
		{"max_results", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.dataQuery(t.Context(), nil, DataQueryInput{Path: filepath.Join(dir, "none.json"), MaxResults: v})
			return err
		}},
		{"max_rows", 10000, "", func(t *testing.T, d *Deps, v int) error {
			_, _, err := d.sqliteQuery(t.Context(), nil, SQLiteQueryInput{Path: filepath.Join(dir, "none.db"), MaxRows: v})
			return err
		}},
	} {
		t.Run(c.arg, func(t *testing.T) { checkRange(t, d, c) })
	}
	// depth is a pointer: 0 is the root alone, so only the cap and the sign are checked.
	for _, v := range []int{0, 10} {
		if _, _, err := d.fsDu(t.Context(), nil, FsDuInput{Path: dir, Depth: &v}); err != nil {
			t.Errorf("depth %d: %v", v, err)
		}
	}
	for v, want := range map[int]string{11: "depth must be at most 10: 11", -1: "depth must not be negative: -1"} {
		if _, _, err := d.fsDu(t.Context(), nil, FsDuInput{Path: dir, Depth: &v}); err == nil || err.Error() != want {
			t.Errorf("depth %d: %v, want %q", v, err, want)
		}
	}
}

// TestOffsetsAreNotNegative: a negative offset is an error in the tools that page by offset.
func TestOffsetsAreNotNegative(t *testing.T) {
	d := newJobWriteDeps(t)
	dir := t.TempDir()
	want := "offset must not be negative: -1"
	for name, call := range map[string]func() error{
		"fs_list": func() error { _, _, err := d.fsList(t.Context(), nil, FsListInput{Path: dir, Offset: -1}); return err },
		"search_find": func() error {
			_, _, err := d.searchFind(t.Context(), nil, SearchFindInput{Path: dir, Offset: -1})
			return err
		},
		"search_grep": func() error {
			_, _, err := d.searchGrep(t.Context(), nil, SearchGrepInput{Pattern: "x", Path: dir, Offset: -1})
			return err
		},
		"fs_manifest": func() error {
			_, _, err := d.fsManifest(t.Context(), nil, FsManifestInput{Path: dir, Offset: -1})
			return err
		},
		"archive_list": func() error {
			_, _, err := d.archiveList(t.Context(), nil, ArchiveListInput{Path: dir, Offset: -1})
			return err
		},
		"job_list":  func() error { _, _, err := d.jobList(t.Context(), nil, JobListInput{Offset: -1}); return err },
		"proc_list": func() error { _, _, err := d.procList(t.Context(), nil, ProcListInput{Offset: -1}); return err },
		"net_list_listeners": func() error {
			_, _, err := d.netListListeners(t.Context(), nil, NetListListenersInput{Offset: -1})
			return err
		},
		"net_list_interfaces": func() error {
			_, _, err := d.netListInterfaces(t.Context(), nil, NetListInterfacesInput{Offset: -1})
			return err
		},
		"net_list_connections": func() error {
			_, _, err := d.netListConnections(t.Context(), nil, NetListConnectionsInput{Offset: -1})
			return err
		},
		"net_get_config": func() error { _, _, err := d.netGetConfig(t.Context(), nil, NetGetConfigInput{Offset: -1}); return err },
		"disk_list":      func() error { _, _, err := d.diskList(t.Context(), nil, DiskListInput{Offset: -1}); return err },
		"log_read_file": func() error {
			_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: dir, Offset: -1})
			return err
		},
	} {
		if err := call(); err == nil || err.Error() != want {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
}

// TestFsReadArgumentRanges checks that fs_read refuses values above the limits and negative values,
// and accepts a negative offset and values at the limits.
func TestFsReadArgumentRanges(t *testing.T) {
	d := readDeps()
	path := writeBytes(t, "a.txt", []byte("a\nb\n"))
	for _, c := range []struct {
		in   FsReadInput
		want string
	}{
		{FsReadInput{Path: path, MaxBytes: 65537}, "max_bytes must be at most 65536 (--max-output): 65537"},
		{FsReadInput{Path: path, ContentEncoding: "base64", MaxBytes: 49153}, "max_bytes must be at most 49152 (3/4 of --max-output for base64): 49153"},
		{FsReadInput{Path: path, LineStart: 1, MaxLines: 100001}, "max_lines must be at most 100000: 100001"},
		{FsReadInput{Path: path, TailLines: 100001}, "tail_lines must be at most 100000: 100001"},
		{FsReadInput{Path: path, LineStart: -1}, "line_start must not be negative: -1"},
		{FsReadInput{Path: path, LineStart: 1, MaxLines: -1}, "max_lines must not be negative: -1"},
		{FsReadInput{Path: path, TailLines: -1}, "tail_lines must not be negative: -1"},
		{FsReadInput{Path: path, MaxBytes: -1}, "max_bytes must not be negative: -1"},
	} {
		if _, _, err := d.fsRead(t.Context(), nil, c.in); err == nil || err.Error() != c.want {
			t.Errorf("%+v: %v, want %q", c.in, err, c.want)
		}
	}
	// A negative offset is not an error: it counts from the end.
	if out := readOK(t, FsReadInput{Path: path, Offset: -2}); out.Content != "b\n" {
		t.Errorf("offset -2: %+v", out)
	}
	// The cap is accepted.
	for _, in := range []FsReadInput{
		{Path: path, LineStart: 1, MaxLines: 100000},
		{Path: path, TailLines: 100000},
		{Path: path, MaxBytes: 65536},
	} {
		if out := readOK(t, in); !out.EOF || out.Content != "a\nb\n" {
			t.Errorf("%+v: %+v", in, out)
		}
	}
}

// TestJobReadNegativeOffsetCountsFromTheEnd: job_read keeps its negative offset, and a negative
// max_bytes is an error.
func TestJobReadNegativeOffsetCountsFromTheEnd(t *testing.T) {
	d := newJobWriteDeps(t)
	j, err := d.Jobs.Start(proc.Spec{Argv: echoArgv("hello")}, jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	<-j.Done()
	_, out, err := d.jobRead(t.Context(), nil, JobReadInput{ID: j.Status().ID, Offset: -3})
	if err != nil || len(out.Output) > 3+2 {
		t.Errorf("offset -3: %q, %v", out.Output, err)
	}
	if _, _, err := d.jobRead(t.Context(), nil, JobReadInput{ID: j.Status().ID, MaxBytes: -1}); err == nil || err.Error() != "max_bytes must not be negative: -1" {
		t.Errorf("max_bytes -1: %v", err)
	}
}

func echoArgv(s string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/d", "/c", "echo", s}
	}
	return []string{"echo", s}
}

// TestPTYSizeRanges: cols and rows are at most 1024 in job_start and job_write; 0 is omitted.
func TestPTYSizeRanges(t *testing.T) {
	d := newJobWriteDeps(t)
	for _, arg := range []string{"cols", "rows"} {
		for v, want := range map[int]string{
			1025:  arg + " must be at most 1024: 1025",
			70000: arg + " must be at most 1024: 70000",
			-1:    arg + " must not be negative: -1",
		} {
			in := JobStartInput{CommandSpec: CommandSpec{Argv: quickArgv()}, PTY: true}
			if arg == "cols" {
				in.Cols = v
			} else {
				in.Rows = v
			}
			if _, _, err := d.jobStart(t.Context(), nil, in); err == nil || err.Error() != want {
				t.Errorf("job_start %s %d: %v, want %q", arg, v, err, want)
			}
		}
	}
	if len(d.Jobs.List()) != 0 {
		t.Fatalf("a job was started: %+v", d.Jobs.List())
	}
	if runtime.GOOS == "windows" {
		return // the checks above are all that runs without a pseudo terminal that stays open
	}
	for _, size := range [][2]int{{1024, 1024}, {0, 0}} {
		in := JobStartInput{CommandSpec: CommandSpec{Argv: []string{"sleep", "60"}}, PTY: true, Cols: size[0], Rows: size[1]}
		if _, _, err := d.jobStart(t.Context(), nil, in); err != nil {
			t.Errorf("job_start %v: %v", size, err)
		}
	}
}

// TestJobWriteRejectsTerminalSizeBeforeResizing: a size above the cap is refused and the terminal
// keeps its size.
func TestJobWriteRejectsTerminalSizeBeforeResizing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the terminal size is read from a running pty job")
	}
	d := newJobWriteDeps(t)
	j, err := d.Jobs.Start(proc.Spec{Argv: []string{"sleep", "60"}}, jobs.StartOptions{PTY: true, Cols: 80, Rows: 24, KeepStdin: true})
	if err != nil {
		t.Fatal(err)
	}
	id := j.Status().ID
	rows := func() int {
		text, _, _, err := j.Screen()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(text, "\n") + 1
	}
	before := rows()
	for _, in := range []JobWriteInput{
		{ID: id, Cols: 70000, Rows: 30},
		{ID: id, Cols: 100, Rows: 70000},
		{ID: id, Cols: 1025, Rows: 30},
		{ID: id, Cols: -1, Rows: 30},
	} {
		if _, _, err := d.jobWrite(context.Background(), nil, in); err == nil || !strings.Contains(err.Error(), "cols must") && !strings.Contains(err.Error(), "rows must") {
			t.Errorf("%+v: %v", in, err)
		}
		if got := rows(); got != before {
			t.Fatalf("%+v: the terminal has %d rows, want the unchanged %d", in, got, before)
		}
	}
	if _, _, err := d.jobWrite(context.Background(), nil, JobWriteInput{ID: id, Cols: 70000, Rows: 30}); err == nil || err.Error() != "cols must be at most 1024: 70000" {
		t.Errorf("cols 70000: %v", err)
	}
	// The cap itself resizes.
	if _, _, err := d.jobWrite(context.Background(), nil, JobWriteInput{ID: id, Cols: 1024, Rows: 30}); err != nil {
		t.Fatal(err)
	}
	if got := rows(); got != 30 {
		t.Errorf("after a valid resize the terminal has %d rows, want 30", got)
	}
}

// TestLogReadFileWaitRange: wait_ms is at most 60000 and at most --timeout.
func TestLogReadFileWaitRange(t *testing.T) {
	d := logDeps()
	path := writeBytes(t, "a.log", []byte("x\n"))
	call := func(v int) error {
		_, _, err := d.logReadFile(t.Context(), nil, LogReadFileInput{Path: path, Cursor: "bad", WaitMS: v})
		return err
	}
	d.Cfg.DefaultTimeout = 2 * time.Minute
	d.Cfg.MaxTimeout = time.Hour
	if err := call(60001); err == nil || err.Error() != "wait_ms must be at most 60000: 60001" {
		t.Errorf("above 60000: %v", err)
	}
	if err := call(60000); isRangeError(err) {
		t.Errorf("60000: %v", err)
	}
	d.Cfg.DefaultTimeout = 30 * time.Second
	if err := call(30001); err == nil || err.Error() != "wait_ms must be at most 30000 (--timeout): 30001" {
		t.Errorf("above --timeout: %v", err)
	}
	if err := call(30000); isRangeError(err) {
		t.Errorf("30000: %v", err)
	}
	if err := call(-1); err == nil || err.Error() != "wait_ms must not be negative: -1" {
		t.Errorf("-1: %v", err)
	}
}

// TestRangeErrorsKeepTheirMessages: the errors of arguments with a lower bound above 1, and the
// count errors, keep their wording.
func TestRangeErrorsKeepTheirMessages(t *testing.T) {
	if err := validateSampleMS(50); err == nil || err.Error() != "sample_ms must be 0 or between 100 and 5000" {
		t.Errorf("sample_ms: %v", err)
	}
	d := newJobWriteDeps(t)
	targets := make([]string, 101)
	if _, _, err := d.netCheck(t.Context(), nil, NetCheckInput{Targets: targets}); err == nil || err.Error() != "at most 100 targets" {
		t.Errorf("targets: %v", err)
	}
}
