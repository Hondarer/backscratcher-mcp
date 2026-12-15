package tools

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// rcodeTruncated is a marker, not a DNS response code: the reply sets the TC bit.
const rcodeTruncated dnsmessage.RCode = 0xFFFF

func dnsName(s string) dnsmessage.Name { return dnsmessage.MustNewName(s) }

// testDNSAnswer answers the questions of the test zone. It returns the response code and answers.
func testDNSAnswer(q dnsmessage.Question, webIP [4]byte, viaUDP bool) (dnsmessage.RCode, []dnsmessage.Resource) {
	h := func(t dnsmessage.Type) dnsmessage.ResourceHeader {
		return dnsmessage.ResourceHeader{Name: q.Name, Type: t, Class: dnsmessage.ClassINET, TTL: 60}
	}
	name := q.Name.String()
	switch {
	case name == "web.test." && q.Type == dnsmessage.TypeA:
		return dnsmessage.RCodeSuccess, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.AResource{A: webIP}}}
	case name == "svc.test." && q.Type == dnsmessage.TypeA:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.AResource{A: [4]byte{192, 0, 2, 1}}}}
	case name == "svc.test." && q.Type == dnsmessage.TypeAAAA:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.AAAAResource{AAAA: [16]byte{0x20, 0x01, 0x0d, 0xb8, 15: 1}}}}
	case name == "alias.test." && q.Type == dnsmessage.TypeCNAME:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.CNAMEResource{CNAME: dnsName("svc.test.")}}}
	case name == "svc.test." && q.Type == dnsmessage.TypeMX:
		return 0, []dnsmessage.Resource{
			{Header: h(q.Type), Body: &dnsmessage.MXResource{Pref: 20, MX: dnsName("mx2.svc.test.")}},
			{Header: h(q.Type), Body: &dnsmessage.MXResource{Pref: 10, MX: dnsName("mx1.svc.test.")}},
		}
	case name == "svc.test." && q.Type == dnsmessage.TypeTXT:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.TXTResource{TXT: []string{"v=test", "hello"}}}}
	case name == "big.test." && q.Type == dnsmessage.TypeTXT:
		if viaUDP {
			return rcodeTruncated, nil
		}
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.TXTResource{TXT: []string{"from-tcp"}}}}
	case name == "svc.test." && q.Type == dnsmessage.TypeSRV:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.SRVResource{Priority: 1, Weight: 2, Port: 8443, Target: dnsName("host.svc.test.")}}}
	case name == "svc.test." && q.Type == dnsmessage.TypeNS:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.NSResource{NS: dnsName("ns1.svc.test.")}}}
	case name == "1.2.0.192.in-addr.arpa." && q.Type == dnsmessage.TypePTR:
		return 0, []dnsmessage.Resource{{Header: h(q.Type), Body: &dnsmessage.PTRResource{PTR: dnsName("svc.test.")}}}
	}
	return dnsmessage.RCodeNameError, nil
}

func dnsReply(req []byte, webIP [4]byte, viaUDP bool) []byte {
	var p dnsmessage.Parser
	hdr, err := p.Start(req)
	if err != nil {
		return nil
	}
	q, err := p.Question()
	if err != nil {
		return nil
	}
	rc, ans := testDNSAnswer(q, webIP, viaUDP)
	resp := dnsmessage.Header{ID: hdr.ID, Response: true, Authoritative: true, RCode: rc}
	if rc == rcodeTruncated {
		resp.RCode, resp.Truncated = 0, true
	}
	b := dnsmessage.NewBuilder(nil, resp)
	b.EnableCompression()
	b.StartQuestions()
	b.Question(q)
	b.StartAnswers()
	for _, a := range ans {
		switch body := a.Body.(type) {
		case *dnsmessage.AResource:
			b.AResource(a.Header, *body)
		case *dnsmessage.AAAAResource:
			b.AAAAResource(a.Header, *body)
		case *dnsmessage.CNAMEResource:
			b.CNAMEResource(a.Header, *body)
		case *dnsmessage.MXResource:
			b.MXResource(a.Header, *body)
		case *dnsmessage.TXTResource:
			b.TXTResource(a.Header, *body)
		case *dnsmessage.SRVResource:
			b.SRVResource(a.Header, *body)
		case *dnsmessage.NSResource:
			b.NSResource(a.Header, *body)
		case *dnsmessage.PTRResource:
			b.PTRResource(a.Header, *body)
		}
	}
	out, _ := b.Finish()
	return out
}

// startTestDNS serves the test zone over UDP and TCP on one 127.0.0.1 port and returns it as host:port.
// The A record of web.test points to webIP.
func startTestDNS(t *testing.T, webIP [4]byte) (addr string, queries *atomic.Int32) {
	t.Helper()
	queries = new(atomic.Int32)
	var uc net.PacketConn
	var tl net.Listener
	for range 20 {
		var err error
		if uc, err = net.ListenPacket("udp4", "127.0.0.1:0"); err != nil {
			t.Skipf("cannot listen on UDP: %v", err)
		}
		if tl, err = net.Listen("tcp4", uc.LocalAddr().String()); err == nil {
			break
		}
		uc.Close()
		tl = nil
	}
	if tl == nil {
		t.Skip("no free port for UDP and TCP")
	}
	t.Cleanup(func() { uc.Close(); tl.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := uc.ReadFrom(buf)
			if err != nil {
				return
			}
			queries.Add(1)
			if r := dnsReply(buf[:n], webIP, true); r != nil {
				uc.WriteTo(r, from)
			}
		}
	}()
	go func() {
		for {
			c, err := tl.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				var l [2]byte
				if _, err := io.ReadFull(c, l[:]); err != nil {
					return
				}
				req := make([]byte, binary.BigEndian.Uint16(l[:]))
				if _, err := io.ReadFull(c, req); err != nil {
					return
				}
				queries.Add(1)
				r := dnsReply(req, webIP, false)
				c.Write(binary.BigEndian.AppendUint16(nil, uint16(len(r))))
				c.Write(r)
			}()
		}
	}()
	return uc.LocalAddr().String(), queries
}

func TestNetCheckDNSTypes(t *testing.T) {
	ns, _ := startTestDNS(t, [4]byte{127, 0, 0, 1})
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	in := NetCheckInput{Targets: []string{"svc.test", "alias.test", "192.0.2.1", "big.test"}, Nameserver: ns, DNSTypes: []string{"a", "AAAA", "CNAME", "MX", "TXT", "SRV", "NS", "PTR", "A"}}
	_, out, err := d.netCheck(context.Background(), nil, in)
	if err != nil {
		t.Fatal(err)
	}
	svc, alias, ip, big := out.Results[0], out.Results[1], out.Results[2], out.Results[3]
	if svc.Nameserver != ns {
		t.Errorf("nameserver = %q, want %q", svc.Nameserver, ns)
	}
	eq := func(name string, got any, want string) {
		t.Helper()
		if s := fmtAny(got); s != want {
			t.Errorf("%s = %s, want %s", name, s, want)
		}
	}
	eq("A", svc.DNSRecords["A"], "[192.0.2.1]")
	eq("AAAA", svc.DNSRecords["AAAA"], "[2001:db8::1]")
	eq("MX", svc.DNSRecords["MX"], "[{mx1.svc.test. 10} {mx2.svc.test. 20}]")
	eq("TXT", svc.DNSRecords["TXT"], "[v=testhello]")
	eq("SRV", svc.DNSRecords["SRV"], "[{host.svc.test. 8443 1 2}]")
	eq("NS", svc.DNSRecords["NS"], "[ns1.svc.test.]")
	if e := svc.DNSErrors["CNAME"]; e == "" {
		t.Errorf("CNAME of a name without CNAME should fail: %+v", svc)
	}
	if e := svc.DNSErrors["PTR"]; !strings.Contains(e, "IP address") {
		t.Errorf("PTR error = %q", e)
	}
	eq("addresses", svc.Addresses, "[192.0.2.1 2001:db8::1]")
	eq("CNAME", alias.DNSRecords["CNAME"], "[svc.test.]")
	eq("PTR", ip.DNSRecords["PTR"], "[svc.test.]")
	// A truncated UDP answer is asked again over TCP.
	eq("TXT over TCP", big.DNSRecords["TXT"], "[from-tcp]")
}

func TestNetCheckNameserverResolvesTCPDestination(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	ns, _ := startTestDNS(t, [4]byte{127, 0, 0, 1})
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	port := ln.Addr().(*net.TCPAddr).Port
	_, out, err := d.netCheck(context.Background(), nil, NetCheckInput{Targets: []string{"web.test:" + strconv.Itoa(port)}, Nameserver: ns})
	if err != nil {
		t.Fatal(err)
	}
	r := out.Results[0]
	if r.Error != "" || r.Connected == nil || !*r.Connected || len(r.Addresses) != 1 || r.Addresses[0] != "127.0.0.1" {
		t.Errorf("result = %+v", r)
	}
	if r.DNSRecords != nil {
		t.Errorf("dns_records without dns_types: %v", r.DNSRecords)
	}
}

func TestNetCheckNameserverArgs(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	for _, in := range []NetCheckInput{
		{Targets: []string{"x"}, DNSTypes: []string{"A", "BOGUS"}},
		{Targets: []string{"x"}, Nameserver: "dns.example.com"},
		{Targets: []string{"x"}, Nameserver: "127.0.0.1:0"},
		{Targets: []string{"x"}, Nameserver: "127.0.0.1:x"},
	} {
		if _, _, err := d.netCheck(context.Background(), nil, in); err == nil {
			t.Errorf("%+v: want an error", in)
		}
	}
	for s, want := range map[string]string{"127.0.0.1": "127.0.0.1:53", "10.0.0.1:5353": "10.0.0.1:5353", "::1": "[::1]:53", "[::1]:5300": "[::1]:5300"} {
		h, p, err := parseNameserver(s)
		if err != nil || net.JoinHostPort(h, strconv.Itoa(p)) != want {
			t.Errorf("parseNameserver(%q) = %q %d %v, want %s", s, h, p, err, want)
		}
	}
}

func TestNetCheckNameserverPolicy(t *testing.T) {
	ns, queries := startTestDNS(t, [4]byte{127, 0, 0, 1})
	p, err := policy.New(policy.Options{DenyPrivate: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: p}
	_, _, err = d.netCheck(context.Background(), nil, NetCheckInput{Targets: []string{"svc.test"}, Nameserver: ns, DNSTypes: []string{"A"}})
	if err == nil || !strings.Contains(err.Error(), "policy") {
		t.Errorf("err = %v, want a policy error", err)
	}
	if n := queries.Load(); n != 0 {
		t.Errorf("%d queries reached the denied name server", n)
	}
}

func fmtAny(v any) string {
	switch x := v.(type) {
	case []string:
		return "[" + strings.Join(x, " ") + "]"
	case []DNSMX:
		parts := make([]string, len(x))
		for i, m := range x {
			parts[i] = "{" + m.Host + " " + strconv.Itoa(int(m.Pref)) + "}"
		}
		return "[" + strings.Join(parts, " ") + "]"
	case []DNSSRV:
		parts := make([]string, len(x))
		for i, m := range x {
			parts[i] = "{" + m.Target + " " + strconv.Itoa(int(m.Port)) + " " + strconv.Itoa(int(m.Priority)) + " " + strconv.Itoa(int(m.Weight)) + "}"
		}
		return "[" + strings.Join(parts, " ") + "]"
	}
	return "<nil>"
}
