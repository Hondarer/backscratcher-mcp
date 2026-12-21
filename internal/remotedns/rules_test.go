package remotedns

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// scriptedResolver returns ips and counts LookupIP calls.
type scriptedResolver struct {
	ips   []net.IP
	calls atomic.Int32
}

func (s *scriptedResolver) LookupIP(context.Context, string, string) ([]net.IP, error) {
	s.calls.Add(1)
	return s.ips, nil
}
func (s *scriptedResolver) LookupCNAME(context.Context, string) (string, error) {
	return "canonical.example.", nil
}

func lookup(t *testing.T, host, family string, r resolver, allow, deny []string) (string, outcome) {
	t.Helper()
	aRules, err := policy.ParseHostRules("--remote-dns-allow-host", allow, false)
	if err != nil {
		t.Fatal(err)
	}
	dRules, err := policy.ParseHostRules("--remote-dns-deny-host", deny, false)
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	done := make(chan outcome, 1)
	go func() {
		defer b.Close()
		done <- serve(context.Background(), b, host, r, aRules, dRules)
	}()
	a.SetDeadline(time.Now().Add(2 * time.Second))
	io.WriteString(a, family+"\n")
	got, err := io.ReadAll(a)
	a.Close()
	o := <-done
	if err != nil {
		t.Fatal(err)
	}
	return string(got), o
}

func TestRemoteDNSHostRules(t *testing.T) {
	public := []net.IP{net.ParseIP("192.0.2.1")}
	private := []net.IP{net.ParseIP("10.1.1.1")}
	mixed := []net.IP{net.ParseIP("10.1.1.1"), net.ParseIP("192.0.2.1"), net.ParseIP("::ffff:192.0.2.1")}
	loopback := []net.IP{net.ParseIP("127.0.0.1")}
	mappedLoop := []net.IP{net.ParseIP("::ffff:127.0.0.1")}
	mappedIMDS := []net.IP{net.ParseIP("::ffff:169.254.169.254")}

	t.Run("no rules answer loopback", func(t *testing.T) {
		r := &scriptedResolver{ips: loopback}
		reply, o := lookup(t, "localhost", "4", r, nil, nil)
		if o.result != ResultResolved || !strings.Contains(reply, "4 127.0.0.1") || r.calls.Load() != 1 {
			t.Fatalf("%q %+v calls=%d", reply, o, r.calls.Load())
		}
	})
	t.Run("deny hostname before resolve", func(t *testing.T) {
		r := &scriptedResolver{ips: public}
		reply, o := lookup(t, "Blocked.Example.", "4", r, []string{"*"}, []string{"blocked.example"})
		if reply != "ERR NONAME\n" || o.result != ResultDenied || o.reason != ReasonHostRules || o.family != "ipv4" || r.calls.Load() != 0 {
			t.Fatalf("%q %+v calls=%d", reply, o, r.calls.Load())
		}
	})
	t.Run("deny port does not match a lookup", func(t *testing.T) {
		r := &scriptedResolver{ips: public}
		reply, o := lookup(t, "evil.example", "4", r, nil, []string{"evil.example:80"})
		if o.result != ResultResolved || !strings.Contains(reply, "192.0.2.1") {
			t.Fatalf("%q %+v", reply, o)
		}
		r2 := &scriptedResolver{ips: public}
		reply, o = lookup(t, "evil.example", "4", r2, nil, []string{"evil.example:53"})
		if reply != "ERR NONAME\n" || o.result != ResultDenied || r2.calls.Load() != 0 {
			t.Fatalf("port 53: %q %+v calls=%d", reply, o, r2.calls.Load())
		}
	})
	t.Run("allow glob then public address", func(t *testing.T) {
		r := &scriptedResolver{ips: public}
		reply, o := lookup(t, "ok.example.com", "4", r, []string{"*.example.com"}, nil)
		if o.result != ResultResolved || !strings.Contains(reply, "4 192.0.2.1") || r.calls.Load() != 1 {
			t.Fatalf("%q %+v", reply, o)
		}
	})
	t.Run("allow glob does not keep a denied address", func(t *testing.T) {
		r := &scriptedResolver{ips: private}
		reply, o := lookup(t, "ok.example.com", "4", r, []string{"*.example.com"}, []string{"10.0.0.0/8"})
		if reply != "ERR NONAME\n" || o.result != ResultDenied || o.reason != ReasonHostRules || r.calls.Load() != 1 {
			t.Fatalf("%q %+v calls=%d", reply, o, r.calls.Load())
		}
		r = &scriptedResolver{ips: mixed}
		reply, o = lookup(t, "ok.example.com", "0", r, []string{"*.example.com"}, []string{"10.0.0.0/8"})
		if o.result != ResultResolved || strings.Contains(reply, "10.1.1.1") || !strings.Contains(reply, "192.0.2.1") || strings.Count(reply, "192.0.2.1") != 1 {
			t.Fatalf("filter: %q %+v", reply, o)
		}
	})
	t.Run("deny CIDR filters and keeps the rest", func(t *testing.T) {
		r := &scriptedResolver{ips: mixed}
		reply, o := lookup(t, "example.invalid", "0", r, nil, []string{"10.0.0.0/8"})
		if o.result != ResultResolved || strings.Contains(reply, "10.1.1.1") || !strings.Contains(reply, "4 192.0.2.1") {
			t.Fatalf("%q %+v", reply, o)
		}
	})
	t.Run("allow CIDR keeps only matching addresses", func(t *testing.T) {
		r := &scriptedResolver{ips: mixed}
		reply, o := lookup(t, "example.invalid", "0", r, []string{"192.0.2.0/24"}, nil)
		if o.result != ResultResolved || strings.Contains(reply, "10.1.1.1") || !strings.Contains(reply, "192.0.2.1") {
			t.Fatalf("%q %+v", reply, o)
		}
		r = &scriptedResolver{ips: public}
		reply, o = lookup(t, "example.invalid", "4", r, []string{"203.0.113.0/24"}, nil)
		if reply != "ERR NONAME\n" || o.result != ResultDenied || o.reason != ReasonHostRules {
			t.Fatalf("none permitted: %q %+v", reply, o)
		}
		r = &scriptedResolver{ips: public}
		reply, o = lookup(t, "example.invalid", "4", r, []string{"192.0.2.0/24:80"}, nil)
		if o.result != ResultDenied {
			t.Fatalf("allow port 80 matched a lookup: %q %+v", reply, o)
		}
	})
	t.Run("mapped private addresses", func(t *testing.T) {
		for _, ips := range [][]net.IP{mappedLoop, mappedIMDS} {
			r := &scriptedResolver{ips: ips}
			reply, o := lookup(t, "meta.example", "4", r, []string{"*.example"}, policy.PrivateHostRules().Specs())
			if reply != "ERR NONAME\n" || o.result != ResultDenied || o.reason != ReasonHostRules {
				t.Fatalf("%v: %q %+v", ips, reply, o)
			}
		}
	})
	t.Run("allow list with no CIDR refuses other names", func(t *testing.T) {
		r := &scriptedResolver{ips: public}
		reply, o := lookup(t, "other.example", "4", r, []string{"ok.example"}, nil)
		if reply != "ERR NONAME\n" || o.result != ResultDenied || r.calls.Load() != 0 {
			t.Fatalf("%q %+v calls=%d", reply, o, r.calls.Load())
		}
	})
}

func TestDNSStatusReportsDeniedRules(t *testing.T) {
	var opt channel.Options
	g := RegisterGatewayRules(&opt, policy.HostRules{}, policy.HostRules{})
	st, err := g.Status(StatusInput{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(st)
	if err != nil || strings.Contains(string(raw), "allow_hosts") || strings.Contains(string(raw), "deny_hosts") {
		t.Fatalf("default status %s %v", raw, err)
	}

	allow, err := policy.ParseHostRules("--remote-dns-allow-host", []string{"*.example.com"}, false)
	if err != nil {
		t.Fatal(err)
	}
	deny, err := policy.ParseHostRules("--remote-dns-deny-host", []string{"blocked.example", "10.0.0.0/8"}, false)
	if err != nil {
		t.Fatal(err)
	}
	var ruled channel.Options
	g = RegisterGatewayRules(&ruled, allow, deny)
	r := &scriptedResolver{ips: []net.IP{net.ParseIP("10.1.1.1"), net.ParseIP("192.0.2.1")}}
	reply, o := lookup(t, "ok.example.com", "4", r, allow.Specs(), deny.Specs())
	if o.result != ResultResolved || strings.Contains(reply, "10.1.1.1") {
		t.Fatalf("%q %+v", reply, o)
	}
	g.record("ok.example.com", o, time.Millisecond)
	blocked := &scriptedResolver{ips: []net.IP{net.ParseIP("192.0.2.1")}}
	_, o = lookup(t, "blocked.example", "6", blocked, allow.Specs(), deny.Specs())
	g.record("blocked.example", o, 2*time.Millisecond)
	st, err = g.Status(StatusInput{})
	if err != nil || len(st.AllowHosts) != 1 || st.AllowHosts[0] != "*.example.com" || len(st.DenyHosts) != 2 || len(st.Events) != 2 {
		t.Fatalf("%+v %v", st, err)
	}
	if st.Events[0].Result != ResultResolved || st.Events[0].Reason != ReasonResolved || st.Events[0].Addresses == nil || *st.Events[0].Addresses != 1 {
		t.Fatalf("resolved event %+v", st.Events[0])
	}
	if st.Events[1].Name != "blocked.example" || st.Events[1].Result != ResultDenied || st.Events[1].Reason != ReasonHostRules || st.Events[1].Family != "ipv6" || st.Events[1].Addresses != nil {
		t.Fatalf("denied event %+v", st.Events[1])
	}
	raw, _ = json.Marshal(st)
	text := string(raw)
	for _, want := range []string{`"result":"denied"`, `"reason":"denied by host rules"`, `"allow_hosts"`, `"deny_hosts"`, "10.0.0.0/8"} {
		if !strings.Contains(text, want) {
			t.Fatalf("status lacks %s: %s", want, text)
		}
	}
}
