package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func startTools(t *testing.T, confirm string, hook func(), opts *mcp.ClientOptions, setup func(*mcp.Server)) (*Deps, *mcp.ClientSession) {
	t.Helper()
	logger, err := audit.Open("")
	if err != nil {
		t.Fatal(err)
	}
	pol, err := policy.New(policy.Options{Confirm: confirm}, Catalog())
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: pol, Audit: logger, beforeCheckedOp: hook}
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
	definitions(d, false).Register(srv)
	if setup != nil {
		setup(srv)
	}
	return d, testutil.Connect(t, srv, opts)
}

func allowResult() *mcp.ElicitResult {
	return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}
}

func declineResult() *mcp.ElicitResult {
	return &mcp.ElicitResult{Action: "decline"}
}

func nonceLive(d *Deps, state string) bool {
	nonce, _, _ := strings.Cut(state, ".")
	d.confirmMu.Lock()
	defer d.confirmMu.Unlock()
	_, ok := d.confirmPending[nonce]
	return ok
}

func replaceWithNewFile(path, content string) error {
	if err := os.Rename(path, path+".orig"); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTargetFingerprintStableAndContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	in := FsWriteInput{Path: path}
	a, err := targetFingerprint(in)
	if err != nil {
		t.Fatal(err)
	}
	b, err := targetFingerprint(in)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("fingerprint of an unchanged file differs")
	}
	if err := os.WriteFile(path, []byte("abcd"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := targetFingerprint(in)
	if err != nil {
		t.Fatal(err)
	}
	got, diff := diffTargetState(a, c)
	if !diff || got != path {
		t.Fatalf("diff = %v %q", diff, got)
	}
}

func TestDirectoryFingerprintIgnoresMtime(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	in := FsMkdirInput{Path: dir}
	a, err := targetFingerprint(in)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := targetFingerprint(in)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("a directory's fingerprint changed when an entry inside it changed")
	}
}

func TestNoPathFingerprintRoundTrip(t *testing.T) {
	fp, err := targetFingerprint(struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if len(fp) != 5 || fp[0] != 1 {
		t.Fatalf("empty fingerprint = %x", fp)
	}
	d := &Deps{}
	args := []byte(`{}`)
	state := d.issueConfirmState("env_init", args, fp)
	got, ok := d.consumeConfirmState("env_init", args, state)
	if !ok || !bytes.Equal(got, fp) {
		t.Fatalf("ok=%v fp=%x", ok, got)
	}
}

func TestRegularFileIdentityMatchesOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := readIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := identityOpen(path)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("lstat identity %v, opened identity %v", a, b)
	}
	f, err := openNoFollow(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	c, err := idFromFile(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if c != a {
		t.Fatalf("write descriptor identity %v, lstat identity %v", c, a)
	}
	if mustRead(t, path) != "abc" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestBindTargetsRecordsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, err := bindTargets(context.Background(), FsWriteInput{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	rec, ok := targetsFrom(ctx).get(path)
	if !ok || !rec.exists || !rec.follow || rec.kind != "file" {
		t.Fatalf("record = %+v ok=%v", rec, ok)
	}
	id, err := readIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	if rec.id != id {
		t.Fatalf("recorded %v, lstat %v", rec.id, id)
	}
}

func TestConfirmUnchangedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var message string
	_, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			message = req.Params.Message
			return allowResult(), nil
		},
	}, nil)
	testutil.Call[FsWriteOutput](t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if mustRead(t, path) != "new" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
	if !strings.HasPrefix(message, "backscratcher on ") || !strings.Contains(message, "allow fs_write with ") || !strings.HasSuffix(message, "?") {
		t.Fatalf("prompt = %q", message)
	}
	// The prompt shows the arguments as JSON, so a Windows path has escaped backslashes.
	quoted, _ := json.Marshal(path)
	if !strings.Contains(message, string(quoted)) {
		t.Fatalf("prompt does not show the arguments: %q", message)
	}
	for _, hidden := range []string{"inode", "fingerprint", "device"} {
		if strings.Contains(message, hidden) {
			t.Errorf("prompt contains %q: %q", hidden, message)
		}
	}
}

func TestConfirmContentChangeRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if err := os.WriteFile(path, []byte("changed-longer"), 0o644); err != nil {
				return nil, err
			}
			return allowResult(), nil
		},
	}, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if !strings.Contains(msg, "changed while waiting for confirmation") || !strings.Contains(msg, path) {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "changed-longer" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestConfirmDeleteRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if err := os.Remove(path); err != nil {
				return nil, err
			}
			return allowResult(), nil
		},
	}, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if !strings.Contains(msg, "changed while waiting for confirmation") {
		t.Fatalf("error = %q", msg)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("deleted target was recreated: %v", err)
	}
}

func TestConfirmCreateRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	_, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if err := os.WriteFile(path, []byte("intruder"), 0o644); err != nil {
				return nil, err
			}
			return allowResult(), nil
		},
	}, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if !strings.Contains(msg, "changed while waiting for confirmation") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "intruder" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestConfirmSymlinkSwapRefused(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if err := os.Symlink("old", link); err != nil {
		t.Skip(err)
	}
	precious := filepath.Join(dir, "precious")
	if err := os.WriteFile(precious, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "fs_remove", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if err := os.Remove(link); err != nil {
				return nil, err
			}
			if err := os.Rename(precious, link); err != nil {
				return nil, err
			}
			return allowResult(), nil
		},
	}, nil)
	msg := testutil.CallErr(t, cs, "fs_remove", map[string]any{"path": link})
	if !strings.Contains(msg, "changed while waiting for confirmation") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, link) != "keep" {
		t.Fatalf("precious content = %q", mustRead(t, link))
	}
}

func TestConfirmDeclineIgnoresTargetChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if err := os.WriteFile(path, []byte("changed-longer"), 0o644); err != nil {
				return nil, err
			}
			return declineResult(), nil
		},
	}, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if !strings.Contains(msg, "did not allow") || strings.Contains(msg, "changed while waiting") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "changed-longer" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestConfirmFingerprintMismatchConsumesNonce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32
	var mu sync.Mutex
	var state string
	var args json.RawMessage
	d, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			n := asked.Add(1)
			if n == 1 {
				if err := os.WriteFile(path, []byte("changed-longer"), 0o644); err != nil {
					return nil, err
				}
				return allowResult(), nil
			}
			return declineResult(), nil
		},
	}, func(srv *mcp.Server) {
		srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				if r, ok := req.(*mcp.CallToolRequest); ok && r.Params != nil && r.Params.RequestState != "" {
					mu.Lock()
					if state == "" {
						state = r.Params.RequestState
						args = append(json.RawMessage(nil), r.Params.Arguments...)
					}
					mu.Unlock()
				}
				return next(ctx, method, req)
			}
		})
	})
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if !strings.Contains(msg, "changed while waiting for confirmation") {
		t.Fatalf("error = %q", msg)
	}
	if asked.Load() != 1 {
		t.Fatalf("asked %d times on the refused retry", asked.Load())
	}
	mu.Lock()
	saved, savedArgs := state, args
	mu.Unlock()
	if saved == "" {
		t.Fatal("confirmation state was not issued")
	}
	if nonceLive(d, saved) {
		t.Fatal("a fingerprint mismatch left the nonce pending")
	}
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "fs_write", Arguments: savedArgs,
		InputResponses: mcp.InputResponseMap{confirmID: allowResult()}, RequestState: saved,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(testutil.Text(res), "did not allow") {
		t.Fatalf("replay = %v %q", res.IsError, testutil.Text(res))
	}
	if asked.Load() != 2 {
		t.Fatalf("a spent nonce was accepted again: asked %d", asked.Load())
	}
	if mustRead(t, path) != "changed-longer" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestConfirmTamperedStateDoesNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32
	var mu sync.Mutex
	var state string
	var args json.RawMessage
	d, cs := startTools(t, "fs_write", nil, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			if asked.Add(1) == 1 {
				return allowResult(), nil
			}
			return declineResult(), nil
		},
	}, func(srv *mcp.Server) {
		srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				if r, ok := req.(*mcp.CallToolRequest); ok && r.Params != nil && r.Params.RequestState != "" {
					mu.Lock()
					if state == "" {
						state = r.Params.RequestState
						args = append(json.RawMessage(nil), r.Params.Arguments...)
						parts := strings.Split(state, ".")
						if len(parts) == 3 {
							r.Params.RequestState = parts[0] + "." + parts[1] + "." + flipHex(parts[2])
						}
					}
					mu.Unlock()
				}
				return next(ctx, method, req)
			}
		})
	})
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "pwned"})
	if !strings.Contains(msg, "did not allow") {
		t.Fatalf("error = %q", msg)
	}
	if asked.Load() != 2 {
		t.Fatalf("asked %d times, want the tampered state to be asked again", asked.Load())
	}
	if mustRead(t, path) != "sentinel" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
	mu.Lock()
	saved, savedArgs := state, args
	mu.Unlock()
	if !nonceLive(d, saved) {
		t.Fatal("a tampered state consumed the nonce")
	}
	// The same arguments and the original state still approve the write. A further question
	// is declined, which is what would happen if the nonce had been spent.
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "fs_write", Arguments: savedArgs,
		InputResponses: mcp.InputResponseMap{confirmID: allowResult()}, RequestState: saved,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("original state was refused: %s", testutil.Text(res))
	}
	if asked.Load() != 2 {
		t.Fatalf("the original state was not accepted on its own: asked %d", asked.Load())
	}
	if mustRead(t, path) != "pwned" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestPreOpHookRefusesSwap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hookErr error
	_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "intruder") }, nil, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new"})
	if hookErr != nil {
		t.Fatal(hookErr)
	}
	if !strings.Contains(msg, "changed after it was checked") || !strings.Contains(msg, "nothing was changed") || !strings.Contains(msg, path) {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "intruder" {
		t.Fatalf("swapped file = %q", mustRead(t, path))
	}
	if mustRead(t, path+".orig") != "original" {
		t.Fatalf("original = %q", mustRead(t, path+".orig"))
	}
}

func TestPreOpHookRefusesAtomicSwap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hookErr error
	_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "intruder") }, nil, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "new", "atomic": true})
	if hookErr != nil {
		t.Fatal(hookErr)
	}
	if !strings.Contains(msg, "changed after it was checked") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "intruder" {
		t.Fatalf("swapped file = %q", mustRead(t, path))
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*.backscratcher-tmp-*")); len(left) > 0 {
		t.Fatalf("temporary files left: %v", left)
	}
}

func TestPreOpHookRefusesEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hookErr error
	_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "hello") }, nil, nil)
	msg := testutil.CallErr(t, cs, "fs_edit", map[string]any{"path": path, "old_string": "hello", "new_string": "bye"})
	if hookErr != nil {
		t.Fatal(hookErr)
	}
	if !strings.Contains(msg, "changed after it was checked") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "hello" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestPreOpHookRefusesRemoveMoveChmodMkdirSymlink(t *testing.T) {
	t.Run("remove", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "f.txt")
		if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}
		var hookErr error
		_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "intruder") }, nil, nil)
		msg := testutil.CallErr(t, cs, "fs_remove", map[string]any{"path": path})
		if hookErr != nil {
			t.Fatal(hookErr)
		}
		if !strings.Contains(msg, "changed after it was checked") {
			t.Fatalf("error = %q", msg)
		}
		if mustRead(t, path) != "intruder" {
			t.Fatalf("content = %q", mustRead(t, path))
		}
	})
	t.Run("move", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src")
		dst := filepath.Join(dir, "dst")
		if err := os.WriteFile(src, []byte("data"), 0o644); err != nil {
			t.Fatal(err)
		}
		var hookErr error
		_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(src, "intruder") }, nil, nil)
		msg := testutil.CallErr(t, cs, "fs_move", map[string]any{"source": src, "destination": dst})
		if hookErr != nil {
			t.Fatal(hookErr)
		}
		if !strings.Contains(msg, "changed after it was checked") {
			t.Fatalf("error = %q", msg)
		}
		if mustRead(t, src) != "intruder" {
			t.Fatalf("source = %q", mustRead(t, src))
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatalf("destination was created: %v", err)
		}
	})
	t.Run("chmod", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("fs_chmod is not offered on Windows")
		}
		path := filepath.Join(t.TempDir(), "f.txt")
		if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}
		var hookErr error
		_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "intruder") }, nil, nil)
		msg := testutil.CallErr(t, cs, "fs_chmod", map[string]any{"path": path, "perm": "0600"})
		if hookErr != nil {
			t.Fatal(hookErr)
		}
		if !strings.Contains(msg, "changed after it was checked") {
			t.Fatalf("error = %q", msg)
		}
		if mustRead(t, path) != "intruder" {
			t.Fatalf("content = %q", mustRead(t, path))
		}
	})
	t.Run("mkdir", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "d")
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
		var hookErr error
		_, cs := startTools(t, "", func() {
			if err := os.Remove(path); err != nil {
				hookErr = err
				return
			}
			hookErr = os.WriteFile(path, []byte("file"), 0o644)
		}, nil, nil)
		msg := testutil.CallErr(t, cs, "fs_mkdir", map[string]any{"path": path})
		if hookErr != nil {
			t.Fatal(hookErr)
		}
		if !strings.Contains(msg, "changed after it was checked") {
			t.Fatalf("error = %q", msg)
		}
		if mustRead(t, path) != "file" {
			t.Fatalf("content = %q", mustRead(t, path))
		}
	})
	t.Run("symlink", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "f.txt")
		if err := os.WriteFile(path, []byte("precious"), 0o644); err != nil {
			t.Fatal(err)
		}
		var hookErr error
		_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "still-precious") }, nil, nil)
		msg := testutil.CallErr(t, cs, "fs_symlink", map[string]any{"path": path, "target": "elsewhere", "overwrite": true})
		if hookErr != nil {
			t.Fatal(hookErr)
		}
		if !strings.Contains(msg, "changed after it was checked") {
			t.Fatalf("error = %q", msg)
		}
		fi, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Fatal("the swapped file was replaced with a symlink")
		}
		if mustRead(t, path) != "still-precious" {
			t.Fatalf("content = %q", mustRead(t, path))
		}
	})
}

func TestPreOpHookRefusesHTTPSave(t *testing.T) {
	body := []byte("downloaded")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "saved")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hookErr error
	_, cs := startTools(t, "", func() { hookErr = replaceWithNewFile(path, "intruder") }, nil, nil)
	msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": srv.URL, "save_to": path})
	if hookErr != nil {
		t.Fatal(hookErr)
	}
	if !strings.Contains(msg, "changed after it was checked") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, path) != "intruder" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}

func TestHTTPSaveUnchangedTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("downloaded"))
	}))
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "saved")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "", nil, nil, nil)
	testutil.Call[NetRequestHTTPOutput](t, cs, "net_request_http", map[string]any{"url": srv.URL, "save_to": path})
	if mustRead(t, path) != "downloaded" {
		t.Fatalf("content = %q", mustRead(t, path))
	}
}
