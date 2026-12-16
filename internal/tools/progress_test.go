package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// progressSleepEnv makes TestProgressSleepHelper sleep, so that the test binary can be a long-running job.
const progressSleepEnv = "BACKSCRATCHER_TEST_PROGRESS_SLEEP"

func TestProgressSleepHelper(t *testing.T) {
	if os.Getenv(progressSleepEnv) == "" {
		t.Skip("helper process of the job_read progress test")
	}
	time.Sleep(10 * time.Second)
}

type progressRecorder struct {
	mu   sync.Mutex
	got  []*mcp.ProgressNotificationParams
	opts *mcp.ClientOptions
}

func newProgressRecorder() *progressRecorder {
	r := &progressRecorder{}
	r.opts = &mcp.ClientOptions{ProgressNotificationHandler: func(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.got = append(r.got, req.Params)
	}}
	return r
}

func (r *progressRecorder) snapshot() []*mcp.ProgressNotificationParams {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]*mcp.ProgressNotificationParams(nil), r.got...)
}

// waitFor returns the notifications once at least n have arrived. They are delivered after the
// call returns, in a separate goroutine.
func (r *progressRecorder) waitFor(t *testing.T, n int) []*mcp.ProgressNotificationParams {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if got := r.snapshot(); len(got) >= n {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("got %d progress notifications, want at least %d", len(r.snapshot()), n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func progressDeps(t *testing.T, r *progressRecorder) (*Deps, *mcp.ClientSession) {
	t.Helper()
	logger, err := audit.Open("")
	if err != nil {
		t.Fatal(err)
	}
	shell := "sh"
	if runtime.GOOS == "windows" {
		shell = "cmd"
	}
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted(), Audit: logger, Jobs: jobs.NewManager(shell, 1<<20), DefaultShell: shell}
	t.Cleanup(func() { d.Jobs.StopAll(time.Second) })
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
	definitions(d, false).Register(srv)
	return d, testutil.Connect(t, srv, r.opts)
}

func callWithToken(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, token any) *mcp.CallToolResult {
	t.Helper()
	params := &mcp.CallToolParams{Name: name, Arguments: args}
	if token != nil {
		params.SetProgressToken(token)
	}
	res, err := cs.CallTool(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s failed: %s", name, testutil.Text(res))
	}
	return res
}

func TestProgressFsCopyTotalAndFile(t *testing.T) {
	r := newProgressRecorder()
	_, cs := progressDeps(t, r)
	src := filepath.Join(t.TempDir(), "src")
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, n := range map[string]int{"a.bin": 1000, "sub/b.bin": 2345} {
		if err := os.WriteFile(filepath.Join(src, filepath.FromSlash(name)), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(t.TempDir(), "dst")
	callWithToken(t, cs, "fs_copy", map[string]any{"source": src, "destination": dst, "recursive": true}, "tok-copy")

	// The first notification is sent at once and the last one regardless of the interval; the
	// last reports every byte of the total, which is counted before the copy.
	var got []*mcp.ProgressNotificationParams
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got = r.snapshot(); len(got) >= 2 && got[len(got)-1].Progress == 3345 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(got) < 2 {
		t.Fatalf("got %d notifications, want at least 2", len(got))
	}
	last := got[len(got)-1]
	if last.Progress != 3345 || last.Total != 3345 || last.ProgressToken != "tok-copy" {
		t.Errorf("last = %+v, want 3345 of 3345 with the token", last)
	}
	var named bool
	for _, p := range got {
		if p.Total != 3345 {
			t.Errorf("total = %v, want 3345", p.Total)
		}
		named = named || strings.Contains(p.Message, "a.bin") || strings.Contains(p.Message, "b.bin")
	}
	if !named {
		t.Errorf("no message names the file being copied: %+v", got)
	}
}

func TestProgressNoTokenNoNotification(t *testing.T) {
	r := newProgressRecorder()
	_, cs := progressDeps(t, r)
	dir := t.TempDir()
	src := filepath.Join(dir, "f")
	if err := os.WriteFile(src, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	callWithToken(t, cs, "fs_copy", map[string]any{"source": src, "destination": filepath.Join(dir, "g")}, nil)
	time.Sleep(200 * time.Millisecond)
	if got := r.snapshot(); len(got) != 0 {
		t.Errorf("got %d notifications without a progress token", len(got))
	}
}

func TestProgressScanLogCountsEntriesWithoutTotal(t *testing.T) {
	// scanLog is exercised directly: log_query reads logs of the host, which a test cannot create on every OS.
	read := func(_ context.Context, size int, cursor string) ([]LogEntry, string, error) {
		var start int
		if cursor != "" {
			fmt.Sscanf(cursor, "%d", &start)
		}
		page := make([]LogEntry, 0, size)
		for i := start; i < start+size && i < 30; i++ {
			page = append(page, LogEntry{Message: fmt.Sprintf("m%d", i)})
		}
		next := ""
		if start+size < 30 {
			next = fmt.Sprint(start + size)
		}
		return page, next, nil
	}
	var got []*mcp.ProgressNotificationParams
	pr := &progress{ctx: context.Background(), token: "t", send: func(_ context.Context, p *mcp.ProgressNotificationParams) error {
		got = append(got, p)
		return nil
	}}
	res, err := scanLog(context.Background(), read, "", 100, 10, regexp.MustCompile(`nomatch`), pr)
	if err != nil || res.Scanned != 30 {
		t.Fatalf("scanLog = %+v, %v", res, err)
	}
	if len(got) < 2 {
		t.Fatalf("got %d notifications, want the first page and the last", len(got))
	}
	last := got[len(got)-1]
	if last.Progress != 30 || last.Total != 0 || !strings.Contains(last.Message, "30") {
		t.Errorf("last = %+v, want 30 entries without a total", last)
	}
	if res, err = scanLog(context.Background(), read, "", 100, 10, nil, nil); err != nil || res.Scanned != 10 {
		t.Errorf("scanLog without progress = %+v, %v", res, err)
	}
}

func TestProgressJobReadWaiting(t *testing.T) {
	r := newProgressRecorder()
	d, cs := progressDeps(t, r)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := callWithToken(t, cs, "job_start", map[string]any{
		"argv": []string{exe, "-test.run=^TestProgressSleepHelper$"},
		"env":  map[string]string{progressSleepEnv: "1"},
	}, nil)
	var id string
	if sc, ok := start.StructuredContent.(map[string]any); ok {
		id, _ = sc["id"].(string)
	}
	if id == "" {
		t.Fatalf("no job id in %+v", start.StructuredContent)
	}
	callWithToken(t, cs, "job_read", map[string]any{"id": id, "wait_sec": 2, "until": "never-printed-marker"}, "tok-wait")
	got := r.waitFor(t, 1)
	p := got[0]
	if p.ProgressToken != "tok-wait" || p.Total != 2 || p.Progress <= 0 || p.Progress > 2 {
		t.Errorf("notification = %+v, want progress in (0, 2] of 2", p)
	}
	if !strings.Contains(p.Message, "waiting") {
		t.Errorf("message = %q", p.Message)
	}
	d.Jobs.StopAll(time.Second)
}

func TestProgressJobReadWithoutWaitIsSilent(t *testing.T) {
	r := newProgressRecorder()
	_, cs := progressDeps(t, r)
	start := callWithToken(t, cs, "job_start", map[string]any{"command": "echo hi"}, nil)
	sc, _ := start.StructuredContent.(map[string]any)
	id, _ := sc["id"].(string)
	callWithToken(t, cs, "job_read", map[string]any{"id": id}, "tok")
	time.Sleep(1200 * time.Millisecond)
	if got := r.snapshot(); len(got) != 0 {
		t.Errorf("got %d notifications from a read without wait_sec", len(got))
	}
}
