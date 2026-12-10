//go:build unix

package tools

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

func TestNetExchangeUnreadUnixRequest(t *testing.T) {
	// T10: keep the socket path short even when the system temporary directory is long.
	t.Chdir(t.TempDir())
	const path = "exchange.sock"
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	serveExchange(t, ln, func(conn net.Conn) error {
		// Wait until the request is queued, then close without consuming it.
		f, err := conn.(*net.UnixConn).File()
		if err != nil {
			return err
		}
		defer f.Close()
		fds := []unix.PollFd{{Fd: int32(f.Fd()), Events: unix.POLLIN}}
		for {
			_, err := unix.Poll(fds, 5000)
			if errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil {
				return err
			}
			if fds[0].Revents&unix.POLLIN == 0 {
				return fmt.Errorf("request did not become readable (revents=%#x)", fds[0].Revents)
			}
			return nil
		}
	})
	_, out, err := tlsTestDeps().netExchange(t.Context(), nil, NetExchangeInput{UnixSocket: path, Send: "ping"})
	if err != nil || (out.ReadError == "" && !out.ClosedByPeer) {
		t.Fatalf("out=%+v err=%v", out, err)
	}
}
