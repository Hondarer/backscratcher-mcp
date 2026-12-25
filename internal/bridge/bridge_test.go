package bridge

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
)

// connectBridge wires an agent, bridge, and target backscratcher over in-memory transports.
func connectBridge(t *testing.T, remotePolicy policy.Options, opt Options, copts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	return connectBridgeWith(t, remotePolicy, opt, copts, nil)
}

// connectBridgeWith is connectBridge with tweak applied to the target's configuration.
func connectBridgeWith(t *testing.T, remotePolicy policy.Options, opt Options, copts *mcp.ClientOptions, tweak func(*config.Config)) *mcp.ClientSession {
	t.Helper()
	return connectBridgeVia(t, remotePolicy, opt, copts, tweak, nil)
}

// connectBridgeVia is connectBridgeWith with the bridge's transport to the target wrapped by wrap.
func connectBridgeVia(t *testing.T, remotePolicy policy.Options, opt Options, copts *mcp.ClientOptions, tweak func(*config.Config), wrap func(mcp.Transport) mcp.Transport) *mcp.ClientSession {
	t.Helper()
	if wrap == nil {
		wrap = func(tr mcp.Transport) mcp.Transport { return tr }
	}
	ctx, cancel := context.WithCancel(context.Background())
	cfg := config.Default()
	cfg.LogFile = ""
	cfg.Policy = remotePolicy
	if tweak != nil {
		tweak(&cfg)
	}
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	sess := server.Session{Policy: pol, Audit: al, Transfer: xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al})}
	s, closeServer := server.New(cfg, sess)
	rs, rc := channel.NewPipeTransports()
	var targetOptions channel.Options
	sess.Transfer.Register(&targetOptions)
	// The channel answers the bridge's hello before the connection exists, so the target runs on its own.
	served := make(chan error, 1)
	go func() { served <- s.Run(ctx, channel.Target(rs, targetOptions)) }()
	ls, lc := mcp.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, opt, wrap(rc), ls) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, copts).Connect(ctx, lc, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cs.Close()
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("bridge did not stop")
		}
		select {
		case <-served:
		case <-time.After(5 * time.Second):
			t.Error("target did not stop")
		}
		closeServer()
	})
	return cs
}

func TestRelay(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	names := testutil.ToolSet(t, cs)
	for _, n := range []string{"sys_get_info", "exec_run", "fs_read", "net_request_http", "transfer_push", "transfer_pull"} {
		if !names[n] {
			t.Errorf("tool %s missing", n)
		}
	}
	if !strings.Contains(cs.InitializeResult().Instructions, "transfer_push") {
		t.Error("instructions do not mention transfers")
	}
	info := testutil.Call[struct {
		OS string `json:"os"`
	}](t, cs, "sys_get_info", nil)
	if info.OS != runtime.GOOS {
		t.Errorf("sys_get_info = %+v", info)
	}
	rr, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "backscratcher://help/transfer"})
	if err != nil || !strings.Contains(rr.Contents[0].Text, "transfer_pull") {
		t.Errorf("resource: %v", err)
	}
}

func TestRelayProgressAndConfirm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	var progress, asked atomic.Int32
	cs := connectBridge(t, policy.Options{Confirm: "fs_remove"}, Options{}, &mcp.ClientOptions{
		ProgressNotificationHandler: func(context.Context, *mcp.ProgressNotificationClientRequest) { progress.Add(1) },
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked.Add(1)
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
		},
	})
	p := &mcp.CallToolParams{Name: "exec_run", Arguments: map[string]any{"command": "echo a; sleep 2.2; echo b"}}
	p.SetProgressToken(1)
	if _, err := cs.CallTool(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if progress.Load() == 0 {
		t.Error("no progress notifications were relayed")
	}
	f := filepath.Join(t.TempDir(), "x")
	os.WriteFile(f, nil, 0o644)
	testutil.Call[map[string]any](t, cs, "fs_remove", map[string]any{"path": f})
	if asked.Load() != 1 {
		t.Errorf("asked %d times", asked.Load())
	}
	if _, err := os.Stat(f); err == nil {
		t.Error("file was not removed")
	}
}

type transferOut struct {
	Transferred int `json:"transferred"`
	Unchanged   int `json:"unchanged"`
	Failed      int `json:"failed"`
	Files       []struct {
		Path   string `json:"path"`
		Result string `json:"result"`
		Error  string `json:"error"`
	} `json:"files"`
}

// A local_path that links to a directory is followed, as a deployment that switches releases
// with a link (current -> releases/42) needs.
func TestTransferPushLinkedRoot(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	dir := t.TempDir()
	release := filepath.Join(dir, "releases", "42")
	os.MkdirAll(filepath.Join(release, "sub"), 0o755)
	os.WriteFile(filepath.Join(release, "app.js"), []byte("app\n"), 0o644)
	os.WriteFile(filepath.Join(release, "sub", "b.js"), []byte("b\n"), 0o644)
	current := filepath.Join(dir, "current")
	testutil.LinkDir(t, release, current)

	remote := filepath.Join(t.TempDir(), "remote")
	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": current, "remote_path": remote})
	if out.Transferred != 2 || out.Failed != 0 {
		t.Fatalf("push from a linked directory: %+v", out)
	}
	if got, _ := os.ReadFile(filepath.Join(remote, "sub", "b.js")); string(got) != "b\n" {
		t.Fatalf("pushed sub/b.js: %q", got)
	}
}

// A remote_path that links to a directory is followed in both directions, like local_path.
func TestTransferRemoteLinkedRoot(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	dir := t.TempDir()
	release := filepath.Join(dir, "releases", "42")
	os.MkdirAll(filepath.Join(release, "sub"), 0o755)
	os.WriteFile(filepath.Join(release, "sub", "b.js"), []byte("b\n"), 0o644)
	current := filepath.Join(dir, "current")
	testutil.LinkDir(t, release, current)

	local := filepath.Join(t.TempDir(), "pulled")
	out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": local, "remote_path": current})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("pull from a linked remote directory: %+v", out)
	}
	if got, _ := os.ReadFile(filepath.Join(local, "sub", "b.js")); string(got) != "b\n" {
		t.Fatalf("pulled sub/b.js: %q", got)
	}

	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "app.js"), []byte("app\n"), 0o644)
	out = testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": current})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("push to a linked remote directory: %+v", out)
	}
	if got, _ := os.ReadFile(filepath.Join(release, "app.js")); string(got) != "app\n" {
		t.Fatalf("pushed app.js: %q", got)
	}
	// A single file pushed to the link lands inside the directory it points to.
	f := filepath.Join(t.TempDir(), "one.txt")
	os.WriteFile(f, []byte("one\n"), 0o644)
	testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": f, "remote_path": current})
	if got, _ := os.ReadFile(filepath.Join(release, "one.txt")); string(got) != "one\n" {
		t.Fatalf("pushed one.txt: %q", got)
	}
}

func TestTransfer(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	src := t.TempDir()
	big := make([]byte, 2<<20+12345) // spans nine 256 KiB chunks
	rand.Read(big)
	files := map[string][]byte{
		"a.txt":              []byte("hello\n"),
		"empty":              {},
		"sub/deep/chunk.bin": big[:1<<20],
		"big.bin":            big,
		".git/HEAD":          []byte("ref\n"),
	}
	sourceTime := time.Unix(1600000000, 123456700)
	times := map[string]time.Time{}
	for name, data := range files {
		p := filepath.Join(src, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, data, 0o644)
		times[name] = setFileModTime(t, p, sourceTime.Add(time.Duration(len(times))*time.Hour))
	}
	if runtime.GOOS != "windows" {
		os.Chmod(filepath.Join(src, "a.txt"), 0o755)
	}
	remote := filepath.Join(t.TempDir(), "remote")

	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "exclude": []string{".git"}})
	if out.Transferred != 4 || out.Failed != 0 {
		t.Fatalf("push: %+v", out)
	}
	for name, data := range files {
		got, err := os.ReadFile(filepath.Join(remote, filepath.FromSlash(name)))
		if name == ".git/HEAD" {
			if err == nil {
				t.Error("excluded file was sent")
			}
			continue
		}
		wantFileModTime(t, filepath.Join(remote, filepath.FromSlash(name)), times[name])
		if !bytes.Equal(got, data) {
			t.Errorf("%s differs after push (%d bytes, want %d)", name, len(got), len(data))
		}
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(remote, "a.txt")); fi.Mode().Perm() != 0o755 {
			t.Errorf("mode = %v", fi.Mode())
		}
	}

	// Re-pushing skips unchanged files and refuses modified files without overwrite.
	remoteEmpty := filepath.Join(remote, "empty")
	skippedTime := setFileModTime(t, remoteEmpty, sourceTime.Add(-time.Hour))
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("changed\n"), 0o644)
	out = testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "exclude": []string{".git"}})
	if out.Unchanged != 3 || out.Failed != 1 {
		t.Errorf("second push: %+v", out)
	}
	wantFileModTime(t, remoteEmpty, skippedTime)
	wantFileModTime(t, filepath.Join(remote, "a.txt"), times["a.txt"])
	out = testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "exclude": []string{".git"}, "overwrite": true, "dry_run": true})
	if out.Transferred != 1 {
		t.Errorf("dry run: %+v", out)
	}
	wantFileModTime(t, filepath.Join(remote, "a.txt"), times["a.txt"])
	if b, _ := os.ReadFile(filepath.Join(remote, "a.txt")); string(b) != "hello\n" {
		t.Error("dry run changed the file")
	}
	out = testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "exclude": []string{".git"}, "overwrite": true})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Errorf("overwrite: %+v", out)
	}

	times["a.txt"] = setFileModTime(t, filepath.Join(remote, "a.txt"), sourceTime.Add(-2*time.Hour))
	times["empty"] = skippedTime

	// Send a single file into an existing directory.
	out = testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": filepath.Join(src, "sub", "deep", "chunk.bin"), "remote_path": remote + "/"})
	if _, err := os.Stat(filepath.Join(remote, "chunk.bin")); err != nil || out.Transferred != 1 {
		t.Errorf("single file into dir: %+v %v", out, err)
	}

	times["chunk.bin"] = times["sub/deep/chunk.bin"]
	wantFileModTime(t, filepath.Join(remote, "chunk.bin"), times["chunk.bin"])

	// Pull it back.
	back := filepath.Join(t.TempDir(), "back")
	out = testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote})
	if out.Failed != 0 || out.Transferred != 5 {
		t.Fatalf("pull: %+v", out)
	}
	if got, _ := os.ReadFile(filepath.Join(back, "big.bin")); !bytes.Equal(got, big) {
		t.Error("big.bin differs after pull")
	}
	for name, timestamp := range times {
		if name != ".git/HEAD" {
			wantFileModTime(t, filepath.Join(back, filepath.FromSlash(name)), timestamp)
		}
	}
	localEmpty := filepath.Join(back, "empty")
	skippedTime = setFileModTime(t, localEmpty, sourceTime.Add(-3*time.Hour))
	out = testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote})
	if out.Unchanged != 5 {
		t.Errorf("second pull: %+v", out)
	}
	wantFileModTime(t, localEmpty, skippedTime)
	// Pull uses the same conflict and dry-run rules as push.
	localFile := filepath.Join(back, "a.txt")
	if err := os.WriteFile(localFile, []byte("local change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	conflictTime := setFileModTime(t, localFile, sourceTime.Add(-4*time.Hour))
	for _, tc := range []struct {
		name                string
		overwrite, dryRun   bool
		transferred, failed int
	}{
		{name: "conflict", failed: 1},
		{name: "dry-run conflict", dryRun: true, failed: 1},
		{name: "dry-run overwrite", overwrite: true, dryRun: true, transferred: 1},
		{name: "overwrite", overwrite: true, transferred: 1},
	} {
		t.Run("pull/"+tc.name, func(t *testing.T) {
			out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote, "overwrite": tc.overwrite, "dry_run": tc.dryRun})
			if out.Transferred != tc.transferred || out.Failed != tc.failed || out.Unchanged != 4 {
				t.Fatalf("pull: %+v", out)
			}
			want := "local change\n"
			if tc.overwrite && !tc.dryRun {
				want = "changed\n"
				wantFileModTime(t, localFile, times["a.txt"])
			} else {
				wantFileModTime(t, localFile, conflictTime)
			}
			if got, err := os.ReadFile(localFile); err != nil || string(got) != want {
				t.Errorf("local contents = %q, %v, want %q", got, err, want)
			}
		})
	}
	single := filepath.Join(t.TempDir(), "one.txt")
	testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": single, "remote_path": filepath.Join(remote, "a.txt")})
	wantFileModTime(t, single, times["a.txt"])
	if b, _ := os.ReadFile(single); string(b) != "changed\n" {
		t.Errorf("single pull = %q", b)
	}
}

func TestLocalPolicy(t *testing.T) {
	allowed := t.TempDir()
	cs := connectBridge(t, policy.Options{}, Options{TransferAllowPaths: []string{allowed}}, nil)
	other := filepath.Join(t.TempDir(), "f")
	os.WriteFile(other, []byte("x"), 0o644)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "transfer_push", Arguments: map[string]any{"local_path": other, "remote_path": filepath.Join(t.TempDir(), "f")}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(testutil.Text(res), "policy:") {
		t.Errorf("push outside allowed path: %+v", res.Content)
	}
}

// transfer_pull reads the target's whole tree as a stream of the transfer protocol (the manifest
// operation), to which the target's output limit does not apply.
func TestPullIgnoresTheTargetOutputLimit(t *testing.T) {
	cs := connectBridgeWith(t, policy.Options{}, Options{}, nil, func(cfg *config.Config) { cfg.MaxOutputBytes = 4 << 10 })
	remote := t.TempDir()
	const n = 600
	for i := range n {
		os.WriteFile(filepath.Join(remote, fmt.Sprintf("%04d-%s.txt", i, strings.Repeat("n", 80))), []byte("x"), 0o644)
	}
	back := filepath.Join(t.TempDir(), "back")
	if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote}); out.Transferred != n || out.Failed != 0 {
		t.Fatalf("pull: transferred %d, failed %d", out.Transferred, out.Failed)
	}
}

// The manifest operation of the transfer protocol skips no directories by default, so transfer_pull
// copies .git unless the pull's own exclude argument skips it.
func TestPullKeepsGitUnlessExcluded(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	remote := t.TempDir()
	write := func(rel, data string) {
		t.Helper()
		p := filepath.Join(remote, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "a\n")
	write(".git/HEAD", "ref: refs/heads/main\n")
	write(".git/config", "[core]\n")

	back := filepath.Join(t.TempDir(), "back")
	out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote})
	if out.Transferred != 3 || out.Failed != 0 {
		t.Fatalf("pull: %+v", out)
	}
	if b, err := os.ReadFile(filepath.Join(back, ".git", "HEAD")); err != nil || string(b) != "ref: refs/heads/main\n" {
		t.Fatalf(".git/HEAD = %q, %v", b, err)
	}

	excluded := filepath.Join(t.TempDir(), "excluded")
	out = testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{
		"local_path": excluded, "remote_path": remote, "exclude": []string{".git"},
	})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("pull exclude: %+v", out)
	}
	if _, err := os.Stat(filepath.Join(excluded, ".git", "HEAD")); !os.IsNotExist(err) {
		t.Fatalf(".git was pulled: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(excluded, "a.txt")); err != nil || string(b) != "a\n" {
		t.Fatalf("a.txt = %q, %v", b, err)
	}
}

func TestTransferParallel(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	src := t.TempDir()
	for i := 0; i < 40; i++ {
		os.WriteFile(filepath.Join(src, fmt.Sprintf("f%02d.txt", i)), []byte(strings.Repeat("x", i)), 0o644)
	}
	big := make([]byte, 3<<20)
	rand.Read(big)
	os.WriteFile(filepath.Join(src, "big.bin"), big, 0o644)

	var lists [][]string
	for _, parallel := range []int{1, 4} {
		remote := filepath.Join(t.TempDir(), "remote")
		out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "parallel": parallel})
		if out.Transferred != 41 || out.Failed != 0 {
			t.Fatalf("parallel %d: %+v", parallel, out)
		}
		var paths []string
		for _, f := range out.Files {
			paths = append(paths, f.Path)
		}
		lists = append(lists, paths)
		if got, _ := os.ReadFile(filepath.Join(remote, "big.bin")); !bytes.Equal(got, big) {
			t.Errorf("parallel %d: big.bin differs", parallel)
		}
		back := filepath.Join(t.TempDir(), "back")
		if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote, "parallel": parallel}); out.Transferred != 41 || out.Failed != 0 {
			t.Errorf("pull parallel %d: %+v", parallel, out)
		}
	}
	if !slices.Equal(lists[0], lists[1]) {
		t.Errorf("order differs:\n%v\n%v", lists[0], lists[1])
	}
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "transfer_push", Arguments: map[string]any{"local_path": src, "remote_path": t.TempDir(), "parallel": 17}})
	if err != nil || !res.IsError {
		t.Errorf("parallel 17: %v %+v", err, res)
	}
}
