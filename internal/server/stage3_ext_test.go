package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestSysGetInfoHostDetails(t *testing.T) {
	cs := connect(t)
	info := testutil.Call[struct {
		OS       string    `json:"os"`
		OSDistro string    `json:"os_distro"`
		Kernel   string    `json:"kernel"`
		Uptime   int64     `json:"uptime_sec"`
		Now      string    `json:"now"`
		Timezone string    `json:"timezone"`
		LoadAvg  []float64 `json:"load_avg"`
		Memory   *struct {
			Total     uint64 `json:"total_bytes"`
			Available uint64 `json:"available_bytes"`
			Used      uint64 `json:"used_bytes"`
		} `json:"memory"`
		Cgroup int64 `json:"cgroup_memory_limit_bytes"`
	}](t, cs, "sys_get_info", nil)
	if _, err := time.Parse(time.RFC3339, info.Now); err != nil {
		t.Errorf("now %q: %v", info.Now, err)
	}
	if time.Since(mustParse(t, info.Now)).Abs() > time.Minute {
		t.Errorf("now %q is not the current time", info.Now)
	}
	if info.Timezone == "" {
		t.Error("timezone is empty")
	}
	if info.OS == "linux" || info.OS == "windows" {
		if info.Kernel == "" || info.OSDistro == "" || info.Uptime <= 0 || info.Memory == nil || info.Memory.Total == 0 {
			t.Errorf("host details missing: %+v", info)
		}
	}
	if info.OS == "linux" && len(info.LoadAvg) != 3 {
		t.Errorf("load_avg = %v", info.LoadAvg)
	}
	if info.Memory != nil && info.Memory.Used+info.Memory.Available != info.Memory.Total {
		t.Errorf("memory %+v: used + available != total", *info.Memory)
	}
}

func mustParse(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

type procExtOut struct {
	Processes []struct {
		PID       int    `json:"pid"`
		User      string `json:"user"`
		State     string `json:"state"`
		Memory    uint64 `json:"memory_bytes"`
		CPUTimeMs uint64 `json:"cpu_time_ms"`
		Threads   int    `json:"threads"`
		VSZ       uint64 `json:"vsz_bytes"`
	} `json:"processes"`
	Total      int  `json:"total"`
	Truncated  bool `json:"truncated"`
	NextOffset int  `json:"next_offset"`
}

func TestProcListSortFilterAndPaging(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("CPU time and thread counts are reported on Linux and Windows")
	}
	cs := connect(t)
	self := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"pid": os.Getpid(), "max_processes": 1})
	if len(self.Processes) != 1 || self.Processes[0].PID != os.Getpid() {
		t.Fatalf("self %+v", self)
	}
	if p := self.Processes[0]; p.Threads < 1 || p.VSZ == 0 || p.Memory == 0 {
		t.Errorf("threads, vsz_bytes or memory_bytes missing: %+v", p)
	}
	if runtime.GOOS == "linux" && self.Processes[0].State == "" {
		t.Error("state missing")
	}

	// sort=memory is largest first.
	mem := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"sort": "memory", "max_processes": 50})
	for i := 1; i < len(mem.Processes); i++ {
		if mem.Processes[i].Memory > mem.Processes[i-1].Memory {
			t.Fatalf("memory order broken at %d", i)
		}
	}
	cpu := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"sort": "cpu", "max_processes": 50})
	for i := 1; i < len(cpu.Processes); i++ {
		if cpu.Processes[i].CPUTimeMs > cpu.Processes[i-1].CPUTimeMs {
			t.Fatalf("cpu order broken at %d", i)
		}
	}
	if msg := testutil.CallErr(t, cs, "proc_list", map[string]any{"sort": "bogus"}); !strings.Contains(msg, "unknown sort") {
		t.Errorf("error %q", msg)
	}

	// The user filter keeps only matching owners; the state filter matches the state letter.
	if self.Processes[0].User != "" {
		u := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"user": strings.ToUpper(self.Processes[0].User), "max_processes": 100})
		if len(u.Processes) == 0 {
			t.Error("user filter found nothing")
		}
		for _, p := range u.Processes {
			if !strings.EqualFold(p.User, self.Processes[0].User) && !strings.Contains(strings.ToLower(p.User), strings.ToLower(self.Processes[0].User)) {
				t.Errorf("user %q does not match", p.User)
			}
		}
	}
	if runtime.GOOS == "linux" {
		z := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"state": "r", "max_processes": 100})
		for _, p := range z.Processes {
			if !strings.HasPrefix(p.State, "R") {
				t.Errorf("state %q does not match r", p.State)
			}
		}
	}

	// max_processes pages, and offset continues the same order.
	all := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"max_processes": 10000})
	if all.Total < 3 || len(all.Processes) < 3 {
		t.Fatalf("total %d, %d listed", all.Total, len(all.Processes))
	}
	first := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"max_processes": 2})
	if !first.Truncated || first.NextOffset != 2 || len(first.Processes) != 2 {
		t.Fatalf("first page %+v", first)
	}
	second := testutil.Call[procExtOut](t, cs, "proc_list", map[string]any{"max_processes": 2, "offset": first.NextOffset})
	if len(second.Processes) == 0 || second.Processes[0].PID != all.Processes[2].PID {
		t.Errorf("second page does not continue the first: %+v", second.Processes)
	}
}

func TestProcListFitsOutputLimit(t *testing.T) {
	cs := connectSmallOutput(t)
	// One process may have a command line longer than the limit (a page always has its first item),
	// so only pages of several processes are checked against the limit.
	offset, listed, pages := 0, 0, 0
	for range 1000 {
		out := testutil.Call[map[string]json.RawMessage](t, cs, "proc_list", map[string]any{"max_processes": 10000, "offset": offset})
		items := field("processes")(out)
		size := 0
		for _, it := range items {
			size += len(it) + 1
		}
		if len(items) > 1 && size > smallOutput {
			t.Fatalf("offset %d: %d processes in %d bytes, over the %d-byte limit", offset, len(items), size, smallOutput)
		}
		listed += len(items)
		pages++
		var truncated bool
		var next int
		json.Unmarshal(out["truncated"], &truncated)
		json.Unmarshal(out["next_offset"], &next)
		if !truncated {
			break
		}
		offset = next
	}
	if listed > 20 && pages < 2 {
		t.Errorf("%d processes in one page; the output limit did not apply", listed)
	}
}

func TestDiskListExtendedFields(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("inodes and read_only are reported on Linux")
	}
	cs := connect(t)
	out := testutil.Call[struct {
		Disks []struct {
			Mount       string   `json:"mount"`
			TotalBytes  uint64   `json:"total_bytes"`
			UsedBytes   uint64   `json:"used_bytes"`
			FreeBytes   uint64   `json:"free_bytes"`
			UsedPercent float64  `json:"used_percent"`
			InodesTotal uint64   `json:"inodes_total"`
			InodesFree  *uint64  `json:"inodes_free"`
			InodesPct   *float64 `json:"inodes_used_percent"`
		} `json:"disks"`
		Truncated  bool `json:"truncated"`
		NextOffset int  `json:"next_offset"`
	}](t, cs, "disk_list", map[string]any{"all": true})
	if len(out.Disks) == 0 {
		t.Fatal("no disks")
	}
	withInodes := 0
	for _, d := range out.Disks {
		// used_percent follows df: used / (used + available).
		if den := float64(d.UsedBytes + d.FreeBytes); den > 0 {
			if want := float64(d.UsedBytes) / den * 100; d.UsedPercent < want-0.06 || d.UsedPercent > want+0.06 {
				t.Errorf("%s: used_percent %v, df gives %.2f", d.Mount, d.UsedPercent, want)
			}
		} else if d.UsedPercent != 0 {
			t.Errorf("%s: used_percent %v with nothing used or available", d.Mount, d.UsedPercent)
		}
		if d.InodesTotal > 0 {
			withInodes++
			if d.InodesFree == nil || d.InodesPct == nil || *d.InodesFree > d.InodesTotal || *d.InodesPct < 0 || *d.InodesPct > 100 {
				t.Errorf("%s: inodes %+v", d.Mount, d)
			}
		}
	}
	if withInodes == 0 {
		t.Error("no file system reports inodes")
	}
	rest := testutil.Call[struct {
		Disks []struct{ Mount string } `json:"disks"`
	}](t, cs, "disk_list", map[string]any{"all": true, "offset": 1})
	if len(rest.Disks) != len(out.Disks)-1 {
		t.Errorf("offset 1 returned %d of %d disks", len(rest.Disks), len(out.Disks))
	}
}

func TestDiskListReadOnlyMount(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux mount options")
	}
	mounts, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		t.Skip(err)
	}
	roMounts := map[string]bool{}
	for _, line := range strings.Split(string(mounts), "\n") {
		if f := strings.Fields(line); len(f) > 3 && slices.Contains(strings.Split(f[3], ","), "ro") && !strings.Contains(f[1], `\`) {
			roMounts[f[1]] = true
		}
	}
	cs := connect(t)
	out := testutil.Call[struct {
		Disks []struct {
			Mount    string `json:"mount"`
			ReadOnly bool   `json:"read_only"`
		} `json:"disks"`
	}](t, cs, "disk_list", map[string]any{"all": true})
	for _, d := range out.Disks {
		if d.ReadOnly != roMounts[d.Mount] {
			t.Errorf("%s: read_only %v, mounts say %v", d.Mount, d.ReadOnly, roMounts[d.Mount])
		}
	}
}

func TestNetAndJobListsFitOutputLimit(t *testing.T) {
	cs := connectSmallOutput(t)
	// Many short jobs fill the job list beyond the output limit.
	cmd := "echo " + strings.Repeat("x", 40)
	for range 60 {
		testutil.Call[map[string]any](t, cs, "job_start", map[string]any{"command": cmd})
	}
	pages, all := pageAll(t, cs, "job_list", map[string]any{}, field("jobs"))
	if len(all) < 40 {
		t.Errorf("%d jobs listed, want at least 40", len(all))
	}
	if len(pages) < 2 {
		t.Errorf("%d jobs in one page; the output limit did not apply", len(all))
	}
	// Listeners (Linux and Windows only) and interfaces still list with the new offset argument.
	netTools := []string{"net_list_interfaces"}
	if runtime.GOOS == "linux" || runtime.GOOS == "windows" {
		netTools = append(netTools, "net_list_listeners")
	}
	for _, tool := range netTools {
		testutil.Call[map[string]any](t, cs, tool, map[string]any{"offset": 0})
		testutil.Call[map[string]any](t, cs, tool, nil)
	}
}

func readTailArgs(path string, lines int, extra map[string]any) map[string]any {
	a := map[string]any{"path": path, "tail_lines": lines}
	for k, v := range extra {
		a[k] = v
	}
	return a
}

type tailOut struct {
	Content   string `json:"content"`
	EOF       bool   `json:"eof"`
	Truncated bool   `json:"truncated"`
	Charset   string `json:"charset"`
	SHA256    string `json:"sha256"`
}

func TestFsReadTailLines(t *testing.T) {
	cs := connect(t)
	var sb strings.Builder
	for i := 1; i <= 1000; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	path := writeTail(t, "big.log", []byte(sb.String()))

	got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 3, nil))
	if got.Content != "line 998\nline 999\nline 1000\n" || !got.EOF || got.Truncated {
		t.Errorf("%+v", got)
	}
	got = testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 2, map[string]any{"line_numbers": true}))
	if got.Content != "   999\tline 999\n  1000\tline 1000\n" {
		t.Errorf("line_numbers: %q", got.Content)
	}
	// More lines than the file has returns the whole file.
	got = testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 5000, nil))
	if got.Content != sb.String() || !got.EOF || got.Truncated {
		t.Errorf("whole file: %d bytes, %+v", len(got.Content), got)
	}
	// A tail that is longer than a backward chunk (64 KiB) still starts at a line.
	got = testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 1, nil))
	if got.Content != "line 1000\n" {
		t.Errorf("one line: %q", got.Content)
	}
}

func TestFsReadTailLinesEdgeCases(t *testing.T) {
	cs := connect(t)
	cases := []struct {
		name, body string
		n          int
		want       string
	}{
		{"no final newline", "a\nb\nc", 2, "b\nc"},
		{"final blank line", "a\nb\n\n", 2, "b\n\n"},
		{"crlf", "a\r\nb\r\nc\r\n", 2, "b\r\nc\r\n"},
		{"empty file", "", 3, ""},
		{"single line", "only\n", 1, "only\n"},
		{"utf-8 bom", "\xef\xbb\xbfa\nb\n", 5, "a\nb\n"},
	}
	for _, c := range cases {
		path := writeTail(t, "t.txt", []byte(c.body))
		got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, c.n, nil))
		if got.Content != c.want || !got.EOF {
			t.Errorf("%s: %q, want %q", c.name, got.Content, c.want)
		}
	}

	// The tail of a long file, with its line numbers (tools.TestTailStartAcrossChunks covers a tail of
	// several backward chunks).
	var sb strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&sb, "%05d %s\n", i, strings.Repeat("z", 30))
	}
	path := writeTail(t, "long.log", []byte(sb.String()))
	got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 1500, map[string]any{"line_numbers": true}))
	lines := strings.Split(strings.TrimSuffix(got.Content, "\n"), "\n")
	if len(lines) != 1500 && !got.Truncated {
		t.Fatalf("%d lines, truncated %v", len(lines), got.Truncated)
	}
	if last := lines[len(lines)-1]; !strings.Contains(last, "20000\t19999 ") {
		t.Errorf("last line %q", last)
	}
}

func TestFsReadTailLinesCharsets(t *testing.T) {
	cs := connect(t)
	// Shift_JIS: the tail is found byte-wise and decoded.
	sjis := []byte{0x93, 0xfa, 0x96, 0x7b, '\n', 0x8c, 0xea, '\n', 0x83, 0x65, 0x83, 0x58, 0x83, 0x67, '\n'}
	got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(writeTail(t, "sjis.txt", sjis), 2, map[string]any{"charset": "shift_jis"}))
	if got.Content != "語\nテスト\n" {
		t.Errorf("shift_jis: %q", got.Content)
	}
	// UTF-16 LE with BOM falls back to a forward read.
	u16 := []byte{0xff, 0xfe}
	for _, r := range "a\nb\nc\n" {
		u16 = append(u16, byte(r), 0)
	}
	got = testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(writeTail(t, "u16.txt", u16), 2, map[string]any{"line_numbers": true}))
	if got.Content != "     2\tb\n     3\tc\n" {
		t.Errorf("utf-16: %q", got.Content)
	}
}

func TestFsReadTailLinesProc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc")
	}
	cs := connect(t)
	whole := testutil.Call[tailOut](t, cs, "fs_read", map[string]any{"path": "/proc/self/status"})
	want := strings.Split(strings.TrimSuffix(whole.Content, "\n"), "\n")
	got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs("/proc/self/status", 3, nil))
	lines := strings.Split(strings.TrimSuffix(got.Content, "\n"), "\n")
	// The values (context switch counts and the like) change between the two reads: compare the names.
	name := func(line string) string { k, _, _ := strings.Cut(line, ":"); return k }
	if len(lines) != 3 || name(lines[2]) != name(want[len(want)-1]) || name(lines[0]) != name(want[len(want)-3]) {
		t.Errorf("tail of /proc/self/status = %q", got.Content)
	}
}

func TestFsReadTailLinesTruncatesOldest(t *testing.T) {
	cs := connectSmallOutput(t)
	var sb strings.Builder
	for i := 1; i <= 2000; i++ {
		fmt.Fprintf(&sb, "row-%04d %s\n", i, strings.Repeat("q", 40))
	}
	path := writeTail(t, "rows.log", []byte(sb.String()))
	got := testutil.Call[tailOut](t, cs, "fs_read", readTailArgs(path, 2000, nil))
	if !got.Truncated || len(got.Content) > smallOutput || !strings.HasSuffix(got.Content, "row-2000 "+strings.Repeat("q", 40)+"\n") {
		t.Errorf("truncated %v, %d bytes, ends %q", got.Truncated, len(got.Content), got.Content[max(0, len(got.Content)-60):])
	}
	if !strings.HasPrefix(got.Content, "row-") {
		t.Errorf("starts mid-line: %q", got.Content[:20])
	}
}

func TestFsReadTailLinesArgumentChecks(t *testing.T) {
	cs := connect(t)
	path := writeTail(t, "a.txt", []byte("a\nb\n"))
	for name, c := range map[string]struct {
		extra map[string]any
		n     int
		want  string
	}{
		"line_start": {map[string]any{"line_start": 1}, 1, "line_start"},
		"offset":     {map[string]any{"offset": 1}, 1, "offset"},
		"neg offset": {map[string]any{"offset": -1}, 1, "offset"},
		"base64":     {map[string]any{"content_encoding": "base64"}, 1, "text"},
		"negative":   {nil, -1, "tail_lines must not be negative: -1"},
	} {
		if msg := testutil.CallErr(t, cs, "fs_read", readTailArgs(path, c.n, c.extra)); !strings.Contains(msg, c.want) {
			t.Errorf("%s: %q", name, msg)
		}
	}
}

func TestFsEditDiff(t *testing.T) {
	cs := connect(t)
	path := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(path, []byte("one\ntwo\nthree\nfour\n"), 0o644)
	type editOut struct {
		Snippet string `json:"snippet"`
		Diff    string `json:"diff"`
		DryRun  bool   `json:"dry_run"`
	}
	dry := testutil.Call[editOut](t, cs, "fs_edit", map[string]any{"path": path, "old_string": "two\n", "new_string": "", "dry_run": true})
	if !dry.DryRun || !strings.Contains(dry.Diff, "-two\n") || !strings.Contains(dry.Diff, "@@ -1,4 +1,3 @@") || dry.Snippet == "" {
		t.Errorf("dry run: %+v", dry)
	}
	if b, _ := os.ReadFile(path); string(b) != "one\ntwo\nthree\nfour\n" {
		t.Errorf("dry run changed the file: %q", b)
	}
	real := testutil.Call[editOut](t, cs, "fs_edit", map[string]any{"path": path, "old_string": "three", "new_string": "3"})
	want := "@@ -1,4 +1,4 @@\n one\n two\n-three\n+3\n four\n"
	if !strings.Contains(real.Diff, want) || !strings.HasPrefix(real.Diff, "--- ") {
		t.Errorf("diff = %q", real.Diff)
	}
}

func TestFsEditDiffFitsOutputLimit(t *testing.T) {
	cs := connectSmallOutput(t)
	var sb strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&sb, "item %04d old\n", i)
	}
	path := filepath.Join(t.TempDir(), "many.txt")
	os.WriteFile(path, []byte(sb.String()), 0o644)
	out := testutil.Call[struct {
		Diff string `json:"diff"`
	}](t, cs, "fs_edit", map[string]any{"path": path, "old_string": " old", "new_string": " new", "replace_all": true, "dry_run": true})
	if len(out.Diff) > smallOutput/2 || !strings.HasSuffix(out.Diff, "... (diff truncated)\n") {
		t.Errorf("diff %d bytes, ends %q", len(out.Diff), out.Diff[max(0, len(out.Diff)-40):])
	}
}

func TestGrepStage3Options(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("keep\nskip me\nkeep too\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.dat"), []byte("\x7fELF\x00\x00\x00\x01skip\x00\x00\x03\xff\x00"), 0o644)
	os.WriteFile(filepath.Join(dir, "c.txt"), []byte(strings.Repeat("w", 300)+" skip\n"), 0o644)

	out := testutil.Call[struct {
		Matches []struct {
			Line int    `json:"line"`
			Text string `json:"text"`
		} `json:"matches"`
		FilesScanned int `json:"files_scanned"`
		Skipped      int `json:"skipped"`
	}](t, cs, "search_grep", map[string]any{"pattern": "skip", "path": dir, "invert_match": true, "max_line_bytes": 100})
	if len(out.Matches) != 2 || out.Matches[0].Text != "keep" || out.Matches[1].Text != "keep too" {
		// c.txt matches "skip", so with invert_match only the a.txt lines remain.
		t.Errorf("matches %+v", out.Matches)
	}
	if out.FilesScanned != 2 || out.Skipped != 1 {
		t.Errorf("files_scanned %d skipped %d, want 2 and 1 (the binary file)", out.FilesScanned, out.Skipped)
	}
	cut := testutil.Call[grepOut](t, cs, "search_grep", map[string]any{"pattern": "skip", "path": filepath.Join(dir, "c.txt"), "max_line_bytes": 100})
	if len(cut.Matches) != 1 || len(cut.Matches[0].Text) != 100 {
		t.Errorf("max_line_bytes: %+v", cut.Matches)
	}
	msg := testutil.CallErr(t, cs, "search_grep", map[string]any{"pattern": "x", "path": dir, "invert_match": true, "multiline": true})
	if !strings.Contains(msg, "invert_match") {
		t.Errorf("error %q", msg)
	}
}
