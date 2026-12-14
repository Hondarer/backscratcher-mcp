package bridge

import (
	"context"
	"flag"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func parseKeepalive(t *testing.T, args ...string) (Options, error) {
	t.Helper()
	var opt Options
	fs := flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt.AddFlags(fs)
	if err := fs.Parse(args); err != nil {
		return opt, err
	}
	return opt, opt.CheckKeepalive()
}

func TestKeepaliveFlagDefaults(t *testing.T) {
	opt, err := parseKeepalive(t)
	if err != nil || opt.Keepalive != 30*time.Second || opt.KeepaliveTimeout != 30*time.Second {
		t.Fatalf("defaults %v %v: %v", opt.Keepalive, opt.KeepaliveTimeout, err)
	}
	if opt.Keepalive != channel.DefaultKeepalive || opt.KeepaliveTimeout != channel.DefaultKeepaliveTimeout {
		t.Fatal("the flag defaults are not the channel defaults")
	}
}

func TestKeepaliveFlagValues(t *testing.T) {
	for _, tc := range []struct {
		name         string
		args         []string
		interval, to time.Duration
		err          string
	}{
		{"values", []string{"--keepalive", "5s", "--keepalive-timeout", "2m"}, 5 * time.Second, 2 * time.Minute, ""},
		{"disabled", []string{"--keepalive", "0"}, 0, 30 * time.Second, ""},
		{"disabled with a zero timeout", []string{"--keepalive", "0", "--keepalive-timeout", "0"}, 0, 0, ""},
		{"timeout only", []string{"--keepalive-timeout", "1s"}, 30 * time.Second, time.Second, ""},
		{"negative interval", []string{"--keepalive", "-1s"}, 0, 0, "--keepalive must not be negative"},
		{"negative timeout", []string{"--keepalive-timeout", "-1s"}, 0, 0, "--keepalive-timeout must not be negative"},
		{"zero timeout with the default interval", []string{"--keepalive-timeout", "0"}, 0, 0, "--keepalive-timeout must be positive when --keepalive is enabled"},
		{"zero timeout with an interval", []string{"--keepalive", "10s", "--keepalive-timeout", "0s"}, 0, 0, "--keepalive-timeout must be positive when --keepalive is enabled"},
		{"zero timeout given first", []string{"--keepalive-timeout", "0", "--keepalive", "10s"}, 0, 0, "--keepalive-timeout must be positive when --keepalive is enabled"},
		{"a zero timeout replaced by a later one", []string{"--keepalive-timeout", "0", "--keepalive-timeout", "3s"}, 30 * time.Second, 3 * time.Second, ""},
	} {
		opt, err := parseKeepalive(t, tc.args...)
		if tc.err != "" {
			if err == nil || err.Error() != tc.err {
				t.Errorf("%s: %v, want %q", tc.name, err, tc.err)
			}
			continue
		}
		if err != nil || opt.Keepalive != tc.interval || opt.KeepaliveTimeout != tc.to {
			t.Errorf("%s: %v %v: %v", tc.name, opt.Keepalive, opt.KeepaliveTimeout, err)
		}
	}
	var fs flag.FlagSet
	var opt Options
	opt.AddFlags(&fs)
	var usage strings.Builder
	fs.SetOutput(&usage)
	fs.PrintDefaults()
	if !strings.Contains(usage.String(), "-keepalive-timeout") || !strings.Contains(usage.String(), "30s") {
		t.Errorf("usage:\n%s", usage.String())
	}
}

// A Go caller that sets only Keepalive gets the default timeout; Open refuses negative values.
func TestKeepaliveOptionsAreChecked(t *testing.T) {
	if err := (&Options{Keepalive: time.Second}).CheckKeepalive(); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []Options{{Keepalive: -time.Second}, {KeepaliveTimeout: -time.Second}} {
		if _, err := Open(context.Background(), opt, nil, Local{}); err == nil || !strings.Contains(err.Error(), "must not be negative") {
			t.Errorf("%+v: %v", opt, err)
		}
	}
}

func TestBridgeCommandRejectsBadKeepalive(t *testing.T) {
	for _, args := range [][]string{
		{"--keepalive", "-1s", "--", "true"},
		{"--keepalive-timeout", "-1s", "--", "true"},
		{"--keepalive-timeout", "0", "--", "true"},
	} {
		var out, errOut strings.Builder
		code := Main(args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
		if code != cmdline.ExitUsage || !strings.Contains(errOut.String(), "--keepalive") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut.String())
		}
	}
}

// pingCounter counts the ping frames that the bridge writes to the target.
type pingCounter struct {
	mcp.Transport
	n *atomic.Int64
}

func (p pingCounter) OpenStream(ctx context.Context) (io.ReadWriteCloser, error) {
	s, err := p.Transport.(channel.StreamTransport).OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	return &countingStream{ReadWriteCloser: s, n: p.n}, nil
}

type countingStream struct {
	io.ReadWriteCloser
	n *atomic.Int64
}

func (s *countingStream) Write(b []byte) (int, error) {
	if len(b) == 16+8 && b[0] == 0x10 { // a ping frame: 16-byte header and an 8-byte nonce
		s.n.Add(1)
	}
	return s.ReadWriteCloser.Write(b)
}

func waitCount(t *testing.T, n *atomic.Int64, want int64) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for n.Load() < want {
		if time.Now().After(deadline) {
			t.Fatalf("%d pings, want %d", n.Load(), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The options reach the channel: an idle bridge pings, and the session stays open because the
// target answers.
func TestKeepaliveReachesTheChannel(t *testing.T) {
	var pings atomic.Int64
	cs := connectBridgeVia(t, policy.Options{}, Options{Keepalive: 30 * time.Millisecond, KeepaliveTimeout: 2 * time.Second}, nil, nil,
		func(tr mcp.Transport) mcp.Transport { return pingCounter{tr, &pings} })
	waitCount(t, &pings, 3)
	if !testutil.ToolSet(t, cs)["sys_get_info"] {
		t.Fatal("the session does not work after pings")
	}
}

func TestKeepaliveDisabledSendsNoPing(t *testing.T) {
	var pings atomic.Int64
	cs := connectBridgeVia(t, policy.Options{}, Options{}, nil, nil,
		func(tr mcp.Transport) mcp.Transport { return pingCounter{tr, &pings} })
	time.Sleep(300 * time.Millisecond)
	if n := pings.Load(); n != 0 {
		t.Fatalf("%d pings with the keepalive off", n)
	}
	if !testutil.ToolSet(t, cs)["sys_get_info"] {
		t.Fatal("the session does not work")
	}
}
