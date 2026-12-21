package bridge

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
)

// A multi-MiB file goes in one stream in each direction, with the contents, mode and time intact.
func TestTransferLargeFile(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	data := make([]byte, 24<<20+4321)
	rand.Read(data)
	local := filepath.Join(t.TempDir(), "large.bin")
	if err := os.WriteFile(local, data, 0o644); err != nil {
		t.Fatal(err)
	}
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))
	remote := filepath.Join(t.TempDir(), "large.bin")

	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": local, "remote_path": remote})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("push: %+v", out)
	}
	wantContents(t, remote, data)
	wantFileModTime(t, remote, sourceTime)

	back := filepath.Join(t.TempDir(), "back.bin")
	out = testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote})
	if out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("pull: %+v", out)
	}
	wantContents(t, back, data)
	wantFileModTime(t, back, sourceTime)
}

// A tree of many files moves in both directions with parallel streams, and a second run changes
// nothing; delete then removes what the source does not have.
func TestTransferTreeInParallel(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	src := t.TempDir()
	want := map[string][]byte{}
	for i := range 60 {
		name := fmt.Sprintf("d%d/f%02d.bin", i%7, i)
		data := make([]byte, i*9973)
		rand.Read(data)
		p := filepath.Join(src, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, data, 0o644)
		want[name] = data
	}
	remote := filepath.Join(t.TempDir(), "remote")
	for _, parallel := range []int{1, 8, 16} {
		os.RemoveAll(remote)
		out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "parallel": parallel})
		if out.Transferred != len(want) || out.Failed != 0 {
			t.Fatalf("push (parallel %d): %+v", parallel, out)
		}
	}
	for name, data := range want {
		wantContents(t, filepath.Join(remote, filepath.FromSlash(name)), data)
	}
	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote})
	if out.Unchanged != len(want) || out.Transferred != 0 {
		t.Fatalf("second push: %+v", out)
	}

	back := filepath.Join(t.TempDir(), "back")
	out = testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote, "parallel": 16})
	if out.Transferred != len(want) || out.Failed != 0 {
		t.Fatalf("pull: %+v", out)
	}
	for name, data := range want {
		wantContents(t, filepath.Join(back, filepath.FromSlash(name)), data)
	}

	// delete: the destination loses what the source does not have.
	os.WriteFile(filepath.Join(remote, "extra.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(back, "extra-local.txt"), []byte("x"), 0o644)
	dry := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "delete": true, "dry_run": true})
	if dry.Unchanged != len(want) || len(dry.Files) == 0 {
		t.Fatalf("dry_run delete: %+v", dry)
	}
	if _, err := os.Stat(filepath.Join(remote, "extra.txt")); err != nil {
		t.Fatalf("dry_run deleted a file: %v", err)
	}
	testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote, "delete": true})
	if _, err := os.Stat(filepath.Join(remote, "extra.txt")); !os.IsNotExist(err) {
		t.Errorf("push delete left extra.txt: %v", err)
	}
	testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote, "delete": true})
	if _, err := os.Stat(filepath.Join(back, "extra-local.txt")); !os.IsNotExist(err) {
		t.Errorf("pull delete left extra-local.txt: %v", err)
	}
}

// A symbolic link and an empty file and directory survive in both directions.
func TestTransferSymlinksAndEmptyEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symbolic links")
	}
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "empty"), nil, 0o644)
	os.MkdirAll(filepath.Join(src, "emptydir"), 0o755)
	os.WriteFile(filepath.Join(src, "real"), []byte("real"), 0o644)
	os.Symlink("real", filepath.Join(src, "alias"))
	remote := filepath.Join(t.TempDir(), "remote")
	if out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote}); out.Failed != 0 || out.Transferred != 3 {
		t.Fatalf("push: %+v", out)
	}
	if got, err := os.Readlink(filepath.Join(remote, "alias")); err != nil || got != "real" {
		t.Errorf("remote link: %q, %v", got, err)
	}
	if fi, err := os.Stat(filepath.Join(remote, "empty")); err != nil || fi.Size() != 0 {
		t.Errorf("remote empty file: %v, %v", fi, err)
	}
	if fi, err := os.Stat(filepath.Join(remote, "emptydir")); err != nil || !fi.IsDir() {
		t.Errorf("remote empty directory: %v, %v", fi, err)
	}
	back := filepath.Join(t.TempDir(), "back")
	if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote}); out.Failed != 0 || out.Transferred != 3 {
		t.Fatalf("pull: %+v", out)
	}
	if got, err := os.Readlink(filepath.Join(back, "alias")); err != nil || got != "real" {
		t.Errorf("local link: %q, %v", got, err)
	}
}

// exclude reaches the target's manifest: an excluded tree there is neither walked nor hashed. A
// directory that cannot be read would count as an unreadable entry and block delete if it were walked.
func TestTransferExcludeIsNotWalkedOnTheTarget(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory that the user cannot read (POSIX permissions, not root)")
	}
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	remote := t.TempDir()
	os.WriteFile(filepath.Join(remote, "keep.txt"), []byte("keep"), 0o644)
	locked := filepath.Join(remote, "node_modules", "locked")
	os.MkdirAll(locked, 0o755)
	os.WriteFile(filepath.Join(locked, "secret"), []byte("s"), 0o644)
	os.Chmod(locked, 0)
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	local := filepath.Join(t.TempDir(), "local")
	os.MkdirAll(local, 0o755)
	os.WriteFile(filepath.Join(local, "stale.txt"), []byte("stale"), 0o644)
	args := map[string]any{"local_path": local, "remote_path": remote, "delete": true}

	// Without exclude the target walks the unreadable directory: its listing is incomplete and nothing is deleted.
	out := testutil.Call[transferOut](t, cs, "transfer_pull", args)
	if _, err := os.Stat(filepath.Join(local, "stale.txt")); err != nil || !hasRowContaining(out, "incomplete") {
		t.Fatalf("pull without exclude: %+v (stale.txt: %v)", out, err)
	}
	args["exclude"] = []string{"node_modules"}
	os.RemoveAll(filepath.Join(local, "node_modules")) // made by the first pull
	out = testutil.Call[transferOut](t, cs, "transfer_pull", args)
	if out.Failed != 0 || hasRowContaining(out, "incomplete") {
		t.Fatalf("pull with exclude: %+v", out)
	}
	if _, err := os.Stat(filepath.Join(local, "stale.txt")); !os.IsNotExist(err) {
		t.Errorf("stale.txt was not deleted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(local, "node_modules")); !os.IsNotExist(err) {
		t.Errorf("the excluded tree was pulled: %v", err)
	}
}

func hasRowContaining(out transferOut, s string) bool {
	for _, f := range out.Files {
		if strings.Contains(f.Error, s) {
			return true
		}
	}
	return false
}

const secretText = "password=hunter2\napi_key=example_token_0123456789abcdef0123456789abcdef\nAuthorization: Bearer dummy-bearer-token-0123456789abcdef\n"

// Transfers move bytes as they are: --redact on the target neither refuses a file that looks like a
// secret nor rewrites it.
func TestTransferIgnoresRedaction(t *testing.T) {
	cs := connectBridge(t, policy.Options{Redact: true, RedactPatterns: []string{`hunter2`}}, Options{}, nil)
	data := []byte(strings.Repeat(secretText, 200))
	remote := filepath.Join(t.TempDir(), "secrets.txt")
	local := filepath.Join(t.TempDir(), "secrets.txt")
	os.WriteFile(local, data, 0o644)
	if out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": local, "remote_path": remote}); out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("push: %+v", out)
	}
	wantContents(t, remote, data)
	back := filepath.Join(t.TempDir(), "back.txt")
	if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote}); out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("pull: %+v", out)
	}
	wantContents(t, back, data)
	// The same file through the tool is masked, so the redaction is on.
	text := testutil.Call[struct {
		Content string `json:"content"`
	}](t, cs, "fs_read", map[string]any{"path": remote})
	if strings.Contains(text.Content, "hunter2") {
		t.Error("fs_read did not mask the secret: the policy is not active")
	}
}

// With --permit-proxy (the client proxy rides on the same channel) and --redact, transfers still
// move the data intact.
func TestTransferWithProxyAndRedact(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	target, err := clientproxy.NewTarget()
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	cfg := config.Default()
	cfg.LogFile = ""
	cfg.PermitProxy = true
	cfg.Policy = policy.Options{Redact: true}
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, target, al)
	if err != nil {
		t.Fatal(err)
	}
	sess := server.Session{Policy: pol, Audit: al, Proxy: target, Transfer: xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al})}
	srv, stop := server.New(cfg, sess)
	defer stop()
	var targetOptions channel.Options
	target.Register(&targetOptions)
	sess.Transfer.Register(&targetOptions)
	rs, rc := channel.NewPipeTransports()
	go srv.Run(ctx, channel.Target(rs, targetOptions))
	ls, lc := mcp.NewInMemoryTransports()
	go Run(ctx, Options{Proxy: true, ProxyAllowHosts: []string{"allowed.example:443"}}, rc, ls)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, nil).Connect(ctx, lc, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	data := []byte(strings.Repeat(secretText, 5000))
	local := filepath.Join(t.TempDir(), "secrets.txt")
	os.WriteFile(local, data, 0o644)
	remote := filepath.Join(t.TempDir(), "secrets.txt")
	if out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": local, "remote_path": remote}); out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("push: %+v", out)
	}
	wantContents(t, remote, data)
	back := filepath.Join(t.TempDir(), "back.txt")
	if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote}); out.Transferred != 1 || out.Failed != 0 {
		t.Fatalf("pull: %+v", out)
	}
	wantContents(t, back, data)
}

// fs_read with content_encoding base64 is screened by --redact and bounded by the output limit
// when it comes through the bridge, as it is on a direct connection: the bridge has no exception.
func TestFsReadBase64ThroughBridgeKeepsTheLimits(t *testing.T) {
	cs := connectBridgeWith(t, policy.Options{Redact: true}, Options{}, nil, func(cfg *config.Config) { cfg.MaxOutputBytes = 8192 })
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret.txt")
	os.WriteFile(secret, []byte(secretText), 0o644)
	msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": secret, "content_encoding": "base64"})
	if !strings.Contains(msg, "redaction pattern") {
		t.Errorf("base64 read of a secret through the bridge: %q", msg)
	}

	big := filepath.Join(dir, "big.bin")
	data := make([]byte, 1<<20)
	rand.Read(data)
	os.WriteFile(big, data, 0o644)
	got := testutil.Call[struct {
		Content   string `json:"content"`
		Truncated bool   `json:"truncated"`
		EOF       bool   `json:"eof"`
	}](t, cs, "fs_read", map[string]any{"path": big, "content_encoding": "base64"})
	if got.EOF || len(got.Content) == 0 || len(got.Content) > 8192 {
		t.Errorf("base64 read of a large file through the bridge: eof %v, %d characters", got.EOF, len(got.Content))
	}
	if msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": big, "content_encoding": "base64", "max_bytes": 1 << 20}); !strings.Contains(msg, "max_bytes must be at most 6144") {
		t.Errorf("max_bytes above the limit through the bridge: %q", msg)
	}
}

// The bridge needs the target to have negotiated file_transfer and says what to do when it did not:
// its fs_manifest or fs_read tool is off. The text does not suggest updating. --no-transfer relays without it.
func TestBridgeRefusesTargetWithoutFileTransfer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tweak  func(cfg *config.Config)
		policy policy.Options
	}{
		{name: "both files tools off", policy: policy.Options{Tools: "all,-fs_manifest,-fs_read"}},
		{name: "fs_manifest off", policy: policy.Options{Tools: "all,-fs_manifest"}},
		{name: "fs_read off", policy: policy.Options{Tools: "all,-fs_read"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cfg := config.Default()
			cfg.LogFile = ""
			cfg.Policy = tc.policy
			al, _ := audit.Open("")
			pol, err := server.NewPolicy(cfg, nil, al)
			if err != nil {
				t.Fatal(err)
			}
			var opts channel.Options
			// A channel-aware target (it answers the hello); Register leaves file_transfer out when a files tool is off.
			opts.Enable(channel.ForwardLocal)
			xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al}).Register(&opts)
			srv, stop := server.New(cfg, server.Session{Policy: pol, Audit: al})
			defer stop()
			rs, rc := channel.NewPipeTransports()
			go srv.Run(ctx, channel.Target(rs, opts))
			_, err = Open(ctx, Options{}, rc, Local{})
			if err == nil {
				t.Fatal("the bridge started against a target without file_transfer")
			}
			for _, want := range []string{"file_transfer", "fs_manifest and fs_read tools must both be enabled", "--tools", "--no-transfer"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
			for _, bad := range []string{"update", "release"} {
				if strings.Contains(err.Error(), bad) {
					t.Errorf("error %q suggests %q", err, bad)
				}
			}
		})
	}
}

// --no-transfer is a relay: no channel is negotiated, so a target that does not know it works.
func TestBridgeNoTransferNeedsNoChannel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	srv, stop := server.New(cfg, server.Session{Policy: pol, Audit: al})
	defer stop()
	rs, rc := channel.NewPipeTransports()
	if _, err := srv.Connect(ctx, rs, nil); err != nil {
		t.Fatal(err)
	}
	r, err := Open(ctx, Options{NoTransfer: true}, rc, Local{})
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
}

// The target's policy applies to what a bridge asks for over the channel.
func TestTransferTargetPolicy(t *testing.T) {
	t.Run("read-only", func(t *testing.T) {
		cs := connectBridge(t, policy.Options{ReadOnly: true}, Options{}, nil)
		src := t.TempDir()
		os.WriteFile(filepath.Join(src, "f"), []byte("data"), 0o644)
		remote := filepath.Join(t.TempDir(), "remote")
		out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": remote})
		if out.Failed == 0 || !hasRowContaining(out, "started without --allow-write") {
			t.Fatalf("push to a read-only target: %+v", out)
		}
		if _, err := os.Stat(filepath.Join(remote, "f")); !os.IsNotExist(err) {
			t.Errorf("a file was written to a read-only target: %v", err)
		}
		// Reading from it still works.
		os.MkdirAll(remote, 0o755)
		os.WriteFile(filepath.Join(remote, "g"), []byte("g"), 0o644)
		back := filepath.Join(t.TempDir(), "back")
		if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": back, "remote_path": remote}); out.Transferred != 1 || out.Failed != 0 {
			t.Fatalf("pull from a read-only target: %+v", out)
		}
	})
	t.Run("allow-path", func(t *testing.T) {
		allowed, readOnly, outside := t.TempDir(), t.TempDir(), t.TempDir()
		os.WriteFile(filepath.Join(allowed, "in"), []byte("in"), 0o644)
		os.WriteFile(filepath.Join(readOnly, "ro"), []byte("ro"), 0o644)
		os.WriteFile(filepath.Join(outside, "out"), []byte("out"), 0o644)
		cs := connectBridge(t, policy.Options{AllowPaths: []string{allowed}, AllowReadPaths: []string{readOnly}}, Options{}, nil)
		local := t.TempDir()
		os.WriteFile(filepath.Join(local, "new"), []byte("new"), 0o644)

		if out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": local, "remote_path": filepath.Join(allowed, "dest")}); out.Failed != 0 || out.Transferred != 1 {
			t.Errorf("push into an allowed path: %+v", out)
		}
		for _, dir := range []string{readOnly, outside} {
			res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "transfer_push", Arguments: map[string]any{"local_path": local, "remote_path": filepath.Join(dir, "dest")}})
			if err != nil || !strings.Contains(testutil.Text(res), "policy") {
				t.Errorf("push into %s: %v, %s", dir, err, testutil.Text(res))
			}
			if _, err := os.Stat(filepath.Join(dir, "dest")); !os.IsNotExist(err) {
				t.Errorf("%s/dest was created: %v", dir, err)
			}
		}
		if out := testutil.Call[transferOut](t, cs, "transfer_pull", map[string]any{"local_path": filepath.Join(t.TempDir(), "p"), "remote_path": readOnly}); out.Transferred != 1 {
			t.Errorf("pull from a read-only path: %+v", out)
		}
		msg := testutil.CallErr(t, cs, "transfer_pull", map[string]any{"local_path": filepath.Join(t.TempDir(), "p"), "remote_path": outside})
		if !strings.Contains(msg, "policy") {
			t.Errorf("pull from outside the allowed paths: %q", msg)
		}
	})
}

// The transfers leave audit events on the target, with the path, bytes and SHA-256.
func TestTransferAuditOnTheTarget(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "audit.log")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Default()
	cfg.LogFile = logPath
	al, err := audit.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	sess := server.Session{Policy: pol, Audit: al, Transfer: xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al})}
	srv, stop := server.New(cfg, sess)
	defer stop()
	var targetOptions channel.Options
	sess.Transfer.Register(&targetOptions)
	rs, rc := channel.NewPipeTransports()
	go srv.Run(ctx, channel.Target(rs, targetOptions))
	ls, lc := mcp.NewInMemoryTransports()
	go Run(ctx, Options{}, rc, ls)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, nil).Connect(ctx, lc, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	data := bytes.Repeat([]byte("audit "), 1000)
	local := filepath.Join(t.TempDir(), "f")
	os.WriteFile(local, data, 0o644)
	remote := filepath.Join(t.TempDir(), "f")
	testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": local, "remote_path": remote})
	wantRemote, err := json.Marshal(remote)
	if err != nil {
		t.Fatal(err)
	}
	log := testutil.ReadAuditLog(t, logPath)
	for _, want := range []string{`"msg":"transfer_push"`, `"msg":"transfer_manifest"`, `"msg":"transfer_stat"`, string(wantRemote), `"result":"ok"`, `"bytes":6000`} {
		if !strings.Contains(log, want) {
			t.Errorf("the audit log lacks %s:\n%s", want, log)
		}
	}
}
