package tools

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

func frame(stream byte, s string) string {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(s)))
	return string(h) + s
}

// engineFixture is a fake Engine API server on a Unix socket. It records the requests it gets.
type engineFixture struct {
	socket string
	mu     sync.Mutex
	reqs   []string // "METHOD path?query"
}

func (f *engineFixture) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.reqs...)
}

func startEngine(t *testing.T, version string) *engineFixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake engine listens on a Unix socket; Windows reaches the engine through a named pipe (not verified by tests)")
	}
	// Keep the socket path short even when the temporary directory is long.
	t.Chdir(t.TempDir())
	f := &engineFixture{socket: "e.sock"}
	mux := http.NewServeMux()
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, version)
	})
	mux.HandleFunc("/containers/json", func(w http.ResponseWriter, r *http.Request) {
		all := r.URL.Query().Get("all") == "true"
		list := `[{"Id":"aaaaaaaaaaaaffff","Names":["/web"],"Image":"nginx:1","State":"running","Status":"Up 1 hour","Created":1700000000,"Labels":{"app":"w"},"Ports":[{"IP":"0.0.0.0","PrivatePort":80,"PublicPort":8080,"Type":"tcp"},{"PrivatePort":443,"Type":"tcp"}]}`
		if all {
			list += `,{"Id":"bbbbbbbbbbbbffff","Names":["/old-db"],"Image":"Postgres:16","State":"exited","Status":"Exited (1) 2 days ago","Created":1700000100}`
		}
		fmt.Fprint(w, list+"]")
	})
	mux.HandleFunc("/containers/aaaaaaaaaaaaffff/json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Id":"aaaaaaaaaaaaffff","RestartCount":3,"State":{"Health":{"Status":"healthy"}},"Config":{"Tty":false}}`)
	})
	mux.HandleFunc("/containers/web/json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Id":"aaaaaaaaaaaaffff","Config":{"Tty":false}}`)
	})
	mux.HandleFunc("/containers/tty/json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Id":"cccc","Config":{"Tty":true}}`)
	})
	mux.HandleFunc("/containers/aaaaaaaaaaaaffff/logs", func(w http.ResponseWriter, r *http.Request) {
		// A line split over two frames and a final line without a line ending.
		fmt.Fprint(w, frame(1, "2026-12-15T10:00:00.5Z hello out\n")+frame(2, "2026-12-15T10:00:01Z Error: boom\r\n")+
			frame(1, "2026-12-15T10:00:02Z par")+frame(1, "tial\n")+frame(1, "2026-12-15T10:00:03Z last"))
	})
	mux.HandleFunc("/containers/cccc/logs", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "tty one\ntty two\n")
	})
	mux.HandleFunc("/containers/big/json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Id":"dddd","Config":{"Tty":true}}`)
	})
	mux.HandleFunc("/containers/dddd/logs", func(w http.ResponseWriter, r *http.Request) {
		line := strings.Repeat("x", 1<<20-1) + "\n"
		for range engineBodyLimit>>20 + 1 {
			if _, err := io.WriteString(w, line); err != nil {
				return
			}
		}
	})
	mux.HandleFunc("/containers/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"No such container"}`)
	})
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.reqs = append(f.reqs, r.Method+" "+r.URL.RequestURI())
		f.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	ln, err := net.Listen("unix", f.socket)
	if err != nil {
		t.Skipf("cannot listen on a Unix socket here: %v", err)
	}
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return f
}

const dockerVersion = `{"ApiVersion":"1.45","Platform":{"Name":"Docker Engine - Community"},"Components":[{"Name":"Engine"}]}`
const podmanVersion = `{"ApiVersion":"1.41","Platform":{"Name":"podman"},"Components":[{"Name":"Podman Engine"}]}`

func containerDeps() *Deps {
	return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
}

func TestContainerArgsValidation(t *testing.T) {
	d := containerDeps()
	ctx := context.Background()
	for name, in := range map[string]ContainerLogsInput{
		"container required": {},
		"bad container":      {Container: "../etc"},
		"bad grep":           {Container: "web", Grep: "("},
		"bad since":          {Container: "web", Since: "yesterday-ish"},
		"since after until":  {Container: "web", Since: "1h", Until: "2h"},
		"negative tail":      {Container: "web", TailLines: -1},
	} {
		if _, _, err := d.containerLogs(ctx, nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if runtime.GOOS != "windows" {
		_, _, err := d.containerList(ctx, nil, ContainerListInput{Socket: "//./pipe/docker_engine"})
		if err == nil || !strings.Contains(err.Error(), "Windows") {
			t.Errorf("named pipe on %s: %v", runtime.GOOS, err)
		}
	}
}

func TestContainerSocketPolicy(t *testing.T) {
	d := containerDeps()
	pol, err := policy.New(policy.Options{AllowHosts: []string{"unix:/run/allowed/*.sock"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.Policy = pol
	_, _, err = d.containerList(context.Background(), nil, ContainerListInput{Socket: "/var/run/other.sock"})
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("policy: %v", err)
	}
	_, _, err = d.containerLogs(context.Background(), nil, ContainerLogsInput{Socket: "/var/run/other.sock", Container: "web"})
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("policy logs: %v", err)
	}
}

func TestContainerList(t *testing.T) {
	f := startEngine(t, dockerVersion)
	d := containerDeps()
	ctx := context.Background()

	_, out, err := d.containerList(ctx, nil, ContainerListInput{Socket: f.socket})
	if err != nil {
		t.Fatal(err)
	}
	if out.Runtime != "docker" || out.APIVersion != "1.45" || len(out.Containers) != 1 {
		t.Fatalf("%+v", out)
	}
	c := out.Containers[0]
	if c.ID != "aaaaaaaaaaaa" || c.Names[0] != "web" || c.Health != "healthy" || c.RestartCount == nil || *c.RestartCount != 3 ||
		c.Created != "2023-11-14T22:13:20Z" || len(c.Ports) != 2 || c.Ports[0] != "0.0.0.0:8080->80/tcp" || c.Ports[1] != "443/tcp" || c.Labels["app"] != "w" {
		t.Errorf("container: %+v", c)
	}

	_, out, err = d.containerList(ctx, nil, ContainerListInput{Socket: f.socket, All: true, Filter: "POSTGRES"})
	if err != nil || len(out.Containers) != 1 || out.Containers[0].Names[0] != "old-db" || out.Containers[0].RestartCount != nil {
		t.Errorf("all+filter: %+v %v", out, err)
	}

	for _, r := range f.requests() {
		if !strings.HasPrefix(r, "GET ") {
			t.Errorf("not a GET request: %s", r)
		}
	}
}

func TestContainerListPodman(t *testing.T) {
	f := startEngine(t, podmanVersion)
	_, out, err := containerDeps().containerList(context.Background(), nil, ContainerListInput{Socket: f.socket})
	if err != nil || out.Runtime != "podman" {
		t.Errorf("%+v %v", out, err)
	}
}

func TestContainerLogs(t *testing.T) {
	f := startEngine(t, dockerVersion)
	d := containerDeps()
	ctx := context.Background()

	_, out, err := d.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "web", Timestamps: true, TailLines: 50, Since: "1h"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range out.Lines {
		got = append(got, l.Stream+"|"+l.Time+"|"+l.Text)
	}
	want := "stdout|2026-12-15T10:00:00.5Z|hello out,stderr|2026-12-15T10:00:01Z|Error: boom,stdout|2026-12-15T10:00:02Z|partial,stdout|2026-12-15T10:00:03Z|last"
	if strings.Join(got, ",") != want || out.Truncated {
		t.Errorf("lines = %q", got)
	}
	var logReq string
	for _, r := range f.requests() {
		if strings.Contains(r, "/logs") {
			logReq = r
		}
	}
	for _, p := range []string{"tail=50", "timestamps=1", "since=", "stdout=1", "stderr=1"} {
		if !strings.Contains(logReq, p) {
			t.Errorf("logs request %q lacks %s", logReq, p)
		}
	}

	// grep selects lines, case-insensitively unless case_sensitive; without timestamps no time.
	_, out, err = d.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "web", Grep: "error"})
	if err != nil || len(out.Lines) != 1 {
		t.Fatalf("grep: %+v %v", out, err)
	}
	_, out, _ = d.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "web", Grep: "error", CaseSensitive: true})
	if len(out.Lines) != 0 {
		t.Errorf("case_sensitive: %+v", out.Lines)
	}

	// A TTY container has no stream headers and no stream field.
	_, out, err = d.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "tty"})
	if err != nil || len(out.Lines) != 2 || out.Lines[0].Stream != "" || out.Lines[1].Text != "tty two" {
		t.Errorf("tty: %+v %v", out, err)
	}

	// Unknown container.
	if _, _, err = d.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "nope"}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("unknown: %v", err)
	}

	// The output limit drops the oldest lines.
	small := containerDeps()
	small.Cfg.MaxOutputBytes = 80
	_, out, err = small.containerLogs(ctx, nil, ContainerLogsInput{Socket: f.socket, Container: "web", MaxLineBytes: 40})
	if err != nil || !out.Truncated || len(out.Lines) == 0 || !strings.HasSuffix(out.Lines[len(out.Lines)-1].Text, "last") {
		t.Errorf("limit: %+v %v", out, err)
	}
}

// A log over the read limit is an error: what was read of it lacks the newest lines.
func TestContainerLogsTooLarge(t *testing.T) {
	f := startEngine(t, dockerVersion)
	_, out, err := containerDeps().containerLogs(context.Background(), nil, ContainerLogsInput{Socket: f.socket, Container: "big"})
	if err == nil || !strings.Contains(err.Error(), "larger than 64 MiB") || !strings.Contains(err.Error(), "tail_lines") || len(out.Lines) != 0 {
		t.Errorf("%d lines, err = %v", len(out.Lines), err)
	}
}

func TestContainerConnectErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket paths are not used on Windows")
	}
	t.Chdir(t.TempDir())
	_, _, err := containerDeps().containerList(context.Background(), nil, ContainerListInput{Socket: "missing.sock"})
	if err == nil || !strings.Contains(err.Error(), "cannot connect to the container engine") {
		t.Errorf("missing socket: %v", err)
	}
}

func TestContainerCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket paths are not used on Windows")
	}
	t.Chdir(t.TempDir())
	ln, err := net.Listen("unix", "h.sock")
	if err != nil {
		t.Skipf("cannot listen on a Unix socket here: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close() // never answers
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, err = containerDeps().containerList(ctx, nil, ContainerListInput{Socket: "h.sock"})
	if err == nil || time.Since(start) > 5*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
}

func TestParseEngineLogsRaw(t *testing.T) {
	// A body that does not start with a stream header is plain text even for a container without TTY.
	lines := parseEngineLogs([]byte("a\nb"), false, mustAuto(t), false, 100, nil)
	if len(lines) != 2 || lines[1].Text != "b" {
		t.Errorf("%+v", lines)
	}
}

func mustAuto(t *testing.T) textenc.Choice {
	t.Helper()
	ch, err := readCharset("")
	if err != nil {
		t.Fatal(err)
	}
	return ch
}

// A live check against the engine of the host. It skips when there is no reachable engine.
// TestContainerLive reads a real engine when one is reachable. When the docker CLI is present (as on
// the GitHub-hosted Linux runners), it first starts a short-lived container that writes a known
// line, so that the list and the logs are checked against a running container.
func TestContainerLive(t *testing.T) {
	d := containerDeps()
	ctx := context.Background()
	const marker = "backscratcher-live-test"
	started := ""
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("docker"); err == nil {
			out, err := exec.Command("docker", "run", "-d", "--rm", "busybox", "sh", "-c", "echo "+marker+"; sleep 60").Output()
			if err == nil {
				started = strings.TrimSpace(string(out))
				t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", started).Run() })
			} else {
				t.Logf("docker run: %v", err)
			}
		}
	}
	_, out, err := d.containerList(ctx, nil, ContainerListInput{All: true})
	if err != nil {
		if started != "" {
			t.Fatalf("container_list with a running container: %v", err)
		}
		t.Skipf("no reachable container engine: %v", err)
	}
	if out.Runtime == "" || out.APIVersion == "" || out.Socket == "" {
		t.Errorf("incomplete result: %+v", out)
	}
	if started != "" {
		found := false
		for _, c := range out.Containers {
			if strings.HasPrefix(started, c.ID) {
				found = true
			}
		}
		if !found {
			t.Fatalf("started container %s not listed: %+v", started, out.Containers)
		}
		var lout ContainerLogsOutput
		for i := 0; i < 50; i++ { // the container may not have written its line yet
			if _, lout, err = d.containerLogs(ctx, nil, ContainerLogsInput{Container: started[:12], TailLines: 5}); err != nil {
				t.Fatalf("logs of %s: %v", started, err)
			}
			if len(lout.Lines) > 0 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if len(lout.Lines) == 0 || !strings.Contains(lout.Lines[0].Text, marker) {
			t.Fatalf("logs of %s: %+v", started, lout.Lines)
		}
		return
	}
	if len(out.Containers) == 0 {
		t.Skip("the engine has no containers")
	}
	if _, _, err := d.containerLogs(ctx, nil, ContainerLogsInput{Container: out.Containers[0].ID, TailLines: 5}); err != nil {
		t.Errorf("logs of %s: %v", out.Containers[0].ID, err)
	}
}
