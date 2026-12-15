package bridge

import (
	"encoding/json"
	"flag"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func parseProxyIdle(t *testing.T, args ...string) (Options, error) {
	t.Helper()
	var opt Options
	fs := flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt.AddFlags(fs)
	err := fs.Parse(args)
	return opt, err
}

func TestProxyIdleTimeoutFlag(t *testing.T) {
	opt, err := parseProxyIdle(t)
	if err != nil || opt.ProxyIdleTimeout != 0 || opt.ProxyNoIdleTimeout {
		t.Fatalf("unset flag %+v: %v", opt.ProxyIdleTimeout, err)
	}
	d, disabled, err := opt.resolvedProxyIdle()
	if err != nil || disabled || d != clientproxy.DefaultIdleTimeout {
		t.Fatalf("default %v disabled %v: %v", d, disabled, err)
	}

	opt, err = parseProxyIdle(t, "--proxy-idle-timeout", "0")
	if err != nil || opt.ProxyIdleTimeout != 0 || !opt.ProxyNoIdleTimeout {
		t.Fatalf("zero %+v disabled %v: %v", opt.ProxyIdleTimeout, opt.ProxyNoIdleTimeout, err)
	}
	d, disabled, err = opt.resolvedProxyIdle()
	if err != nil || !disabled || d != 0 {
		t.Fatalf("disabled %v %v: %v", d, disabled, err)
	}

	opt, err = parseProxyIdle(t, "--proxy-idle-timeout", "30m")
	if err != nil || opt.ProxyIdleTimeout != 30*time.Minute || opt.ProxyNoIdleTimeout {
		t.Fatalf("30m %+v disabled %v: %v", opt.ProxyIdleTimeout, opt.ProxyNoIdleTimeout, err)
	}
	d, disabled, err = opt.resolvedProxyIdle()
	if err != nil || disabled || d != 30*time.Minute {
		t.Fatalf("30m resolved %v %v: %v", d, disabled, err)
	}

	opt, err = parseProxyIdle(t, "--proxy-idle-timeout", "1s")
	if err != nil || opt.ProxyIdleTimeout != time.Second || opt.ProxyNoIdleTimeout {
		t.Fatalf("1s %+v: %v", opt.ProxyIdleTimeout, err)
	}

	// A later value replaces an earlier one, including turning the limit back on.
	opt, err = parseProxyIdle(t, "--proxy-idle-timeout", "0", "--proxy-idle-timeout", "30m")
	if err != nil || opt.ProxyIdleTimeout != 30*time.Minute || opt.ProxyNoIdleTimeout {
		t.Fatalf("0 then 30m %+v disabled %v: %v", opt.ProxyIdleTimeout, opt.ProxyNoIdleTimeout, err)
	}
	opt, err = parseProxyIdle(t, "--proxy-idle-timeout", "30m", "--proxy-idle-timeout", "0")
	if err != nil || !opt.ProxyNoIdleTimeout || opt.ProxyIdleTimeout != 0 {
		t.Fatalf("30m then 0 %+v disabled %v: %v", opt.ProxyIdleTimeout, opt.ProxyNoIdleTimeout, err)
	}

	for _, v := range []string{"500ms", "-1m"} {
		_, err = parseProxyIdle(t, "--proxy-idle-timeout", v)
		if err == nil || !strings.Contains(err.Error(), "--proxy-idle-timeout must be at least 1s, or 0 to disable") {
			t.Errorf("%s: %v", v, err)
		}
	}

	var fs flag.FlagSet
	var usageOpt Options
	usageOpt.AddFlags(&fs)
	var usage strings.Builder
	fs.SetOutput(&usage)
	fs.PrintDefaults()
	text := usage.String()
	const help = "idle timeout of client proxy connections: a CONNECT tunnel or a plain HTTP body with no traffic for this long is closed, on both ends (0 disables; requires --proxy)"
	if !strings.Contains(text, help) || !strings.Contains(text, "5m0s") {
		t.Errorf("usage:\n%s", text)
	}
}

func TestProxyIdleTimeoutRequiresProxy(t *testing.T) {
	for _, opt := range []Options{
		{ProxyIdleTimeout: 30 * time.Minute},
		{ProxyNoIdleTimeout: true},
	} {
		_, err := newGateway(opt, &channel.Options{})
		if err == nil || !strings.Contains(err.Error(), "--proxy-idle-timeout") || !strings.Contains(err.Error(), "--proxy") {
			t.Fatalf("%+v: %v", opt, err)
		}
	}
	for _, d := range []time.Duration{500 * time.Millisecond, -time.Minute} {
		_, err := newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}, ProxyIdleTimeout: d}, &channel.Options{})
		if err == nil || !strings.Contains(err.Error(), "--proxy-idle-timeout must be at least 1s, or 0 to disable") {
			t.Fatalf("%v: %v", d, err)
		}
	}
}

func TestProxyIdleTimeoutStatus(t *testing.T) {
	g, err := newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}}, &channel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	st, err := g.Status(clientproxy.StatusInput{})
	if err != nil || st.IdleTimeoutMS != int64(clientproxy.DefaultIdleTimeout/time.Millisecond) {
		t.Fatalf("default status %d: %v", st.IdleTimeoutMS, err)
	}

	g, err = newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}, ProxyIdleTimeout: 30 * time.Minute}, &channel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	st, err = g.Status(clientproxy.StatusInput{})
	if err != nil || st.IdleTimeoutMS != 30*time.Minute.Milliseconds() {
		t.Fatalf("30m status %d: %v", st.IdleTimeoutMS, err)
	}

	g, err = newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}, ProxyNoIdleTimeout: true}, &channel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	st, err = g.Status(clientproxy.StatusInput{})
	if err != nil || st.IdleTimeoutMS != 0 {
		t.Fatalf("disabled status %d: %v", st.IdleTimeoutMS, err)
	}
	raw, err := json.Marshal(st)
	if err != nil || !strings.Contains(string(raw), `"idle_timeout_ms":0`) {
		t.Fatalf("disabled JSON %s: %v", raw, err)
	}
}

func TestBridgeCommandProxyIdleTimeout(t *testing.T) {
	for _, args := range [][]string{
		{"--proxy-idle-timeout", "500ms", "--", "true"},
		{"--proxy-idle-timeout", "-1m", "--", "true"},
	} {
		var out, errOut strings.Builder
		code := Main(args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
		if code != cmdline.ExitUsage || !strings.Contains(errOut.String(), "--proxy-idle-timeout must be at least 1s, or 0 to disable") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut.String())
		}
	}
	var out, errOut strings.Builder
	code := Main([]string{"--proxy-idle-timeout", "30m", "--", "true"}, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
	if code == cmdline.ExitUsage || !strings.Contains(errOut.String(), "--proxy-idle-timeout") || !strings.Contains(errOut.String(), "--proxy") {
		t.Fatalf("without --proxy: exit %d, stderr %q", code, errOut.String())
	}
}
