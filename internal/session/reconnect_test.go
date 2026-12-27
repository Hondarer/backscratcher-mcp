package session

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// cuttable wraps the transport of a target so that a test can cut its byte stream.
type cuttable struct {
	mcp.Transport
	hold   <-chan struct{} // OpenStream waits for it to close
	stream atomic.Pointer[io.Closer]
}

func (c *cuttable) OpenStream(ctx context.Context) (io.ReadWriteCloser, error) {
	if c.hold != nil {
		select {
		case <-c.hold:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	s, err := c.Transport.(channel.StreamTransport).OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	var closer io.Closer = s
	c.stream.Store(&closer)
	return s, nil
}

func (c *cuttable) cut() { (*c.stream.Load()).Close() }

func (c *cuttable) Connect(context.Context) (mcp.Connection, error) { panic("the channel is used") }

// session status shows reconnecting while the connection is re-established, and calls work again afterwards.
func TestSessionStatusReconnecting(t *testing.T) {
	shortDir(t)
	first := &cuttable{Transport: backscratcher(t, policy.Options{})}
	hold := make(chan struct{})
	second := &cuttable{Transport: backscratcher(t, policy.Options{}), hold: hold}
	redial := func() mcp.Transport { return second }
	startServe(t, serveOptions{Name: "rc", Remote: first, Bridge: bridge.Options{Reconnect: true, ReconnectTimeout: time.Minute, Redial: redial}})
	first.cut()
	waitState := func(want string) {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if st, err := Status("rc"); err == nil && st.State == want {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("session never reached state %s", want)
	}
	waitState("reconnecting")
	close(hold)
	waitState("ready")
	if st, err := Status("rc"); err != nil || st.EnvironmentRecovery != "not_needed" {
		t.Fatal(st, err)
	}
}
