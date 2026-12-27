package tools

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// This file is the client of the container Engine API (Docker and Podman compatible). It sends
// GET requests only: the request line is written here, so no other method can be produced.

const (
	// engineBodyLimit caps the response body held in memory.
	engineBodyLimit = 64 << 20
	// enginePipePrefix is how a Windows named pipe is written in the socket argument.
	enginePipePrefix = "//./pipe/"
	// engineWindowsPipe is the default Engine API endpoint on Windows.
	engineWindowsPipe = enginePipePrefix + "docker_engine"
	// errPipeBusy is ERROR_PIPE_BUSY: every instance of the named pipe is in use for a moment.
	errPipeBusy = syscall.Errno(231)
)

// engineSockets returns the default Unix sockets in the order they are tried, for the user's
// environment.
func engineSockets() []string {
	socks := []string{"/var/run/docker.sock", "/run/podman/podman.sock"}
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		socks = append(socks, filepath.ToSlash(filepath.Join(dir, "podman", "podman.sock")))
	}
	if home, err := os.UserHomeDir(); err == nil {
		socks = append(socks, filepath.ToSlash(filepath.Join(home, ".docker", "run", "docker.sock")))
	}
	return socks
}

// isEnginePipe reports whether the socket argument names a Windows named pipe.
func isEnginePipe(sock string) bool {
	s := strings.ReplaceAll(sock, `\`, "/")
	return strings.HasPrefix(strings.ToLower(s), enginePipePrefix)
}

// resolveEngineSocket returns the endpoint to connect to: socket when given, else the first
// default that exists (the pipe docker_engine on Windows). It checks the endpoint against the
// policy. A named pipe is written with forward slashes (//./pipe/name) from here on.
func (d *Deps) resolveEngineSocket(socket string) (string, error) {
	if socket == "" {
		if runtime.GOOS == "windows" {
			socket = engineWindowsPipe
		} else {
			for _, s := range engineSockets() {
				if fi, err := os.Stat(s); err == nil && fi.Mode()&os.ModeSocket != 0 {
					socket = s
					break
				}
			}
			if socket == "" {
				return "", failure.Errorf(failure.Missing, "no container engine socket found (tried %s); pass socket", strings.Join(engineSockets(), ", "))
			}
		}
	}
	if isEnginePipe(socket) {
		if runtime.GOOS != "windows" {
			return "", failure.Errorf(failure.Unsupported, "a named pipe socket is available on Windows only; use a Unix socket path")
		}
		socket = enginePipePrefix + strings.ReplaceAll(socket, `\`, "/")[len(enginePipePrefix):]
	}
	if err := d.Policy.CheckUnixSocket(socket); err != nil {
		return "", err
	}
	return socket, nil
}

// dialEngine connects to the Unix socket or the named pipe.
func dialEngine(ctx context.Context, socket string) (io.ReadWriteCloser, error) {
	if !isEnginePipe(socket) {
		var nd net.Dialer
		return nd.DialContext(ctx, "unix", socket)
	}
	name := strings.ReplaceAll(socket, "/", `\`)
	for range 20 {
		// The handle is opened synchronously, so a read and a write cannot run at the same time
		// on it. engineGet therefore writes the whole request before it reads.
		f, err := os.OpenFile(name, os.O_RDWR, 0)
		if !errors.Is(err, errPipeBusy) {
			return f, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	return nil, failure.Temporary(failure.Unknown).Wrap(errors.New("all pipe instances are busy"))
}

// engineError explains a failed connection.
func engineError(socket string, err error) error {
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EACCES) {
		return fmt.Errorf("permission denied for %s: the user needs access to the container engine socket (for Docker, membership in the docker group; for Podman, the rootless socket of the user): %w", socket, err)
	}
	return fmt.Errorf("cannot connect to the container engine at %s (is it running? pass socket for another endpoint): %w", socket, err)
}

// engineResponse is a response of the Engine API.
type engineResponse struct {
	status    int
	body      []byte
	truncated bool // the body was cut at engineBodyLimit
}

// engineGet sends GET path?query and reads the response. The connection is used for this one
// request (Connection: close).
func engineGet(ctx context.Context, socket, path string, query url.Values) (engineResponse, error) {
	conn, err := dialEngine(ctx, socket)
	if err != nil {
		return engineResponse{}, engineError(socket, err)
	}
	target := path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	type result struct {
		res engineResponse
		err error
	}
	done := make(chan result, 1)
	go func() {
		defer conn.Close()
		req := "GET " + target + " HTTP/1.1\r\nHost: container-engine\r\nUser-Agent: backscratcher\r\nAccept: */*\r\nConnection: close\r\n\r\n"
		if _, err := io.WriteString(conn, req); err != nil {
			done <- result{err: err}
			return
		}
		hreq := &http.Request{Method: http.MethodGet}
		resp, err := http.ReadResponse(bufio.NewReader(conn), hreq)
		if err != nil {
			done <- result{err: err}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, engineBodyLimit+1))
		res := engineResponse{status: resp.StatusCode, body: body}
		if len(body) > engineBodyLimit {
			res.body, res.truncated = body[:engineBodyLimit], true
		}
		done <- result{res: res, err: err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			return engineResponse{}, fmt.Errorf("container engine request %s: %w", path, r.err)
		}
		return r.res, nil
	case <-ctx.Done():
		conn.Close() // ends the read at once on a socket; a pipe ends when the engine answers
		return engineResponse{}, ctx.Err()
	}
}

// engineMessage extracts the message of an Engine API error body.
func engineMessage(body []byte) string {
	var m struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &m); err == nil && m.Message != "" {
		return m.Message
	}
	s := strings.TrimSpace(string(body))
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}
