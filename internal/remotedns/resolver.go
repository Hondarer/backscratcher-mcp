// Package remotedns resolves target getaddrinfo requests on the bridge's network.
package remotedns

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
)

const timeout = 3 * time.Second

// Results and reasons of a lookup in dns_status and in the target's audit log. Reasons never
// carry raw network errors.
const (
	ResultResolved = "resolved"
	ResultNotFound = "not_found"
	ResultFailed   = "failed"
	ResultDenied   = "denied"

	ReasonResolved      = "resolved"
	ReasonNotFound      = "name not found"
	ReasonTimeout       = "lookup timeout"
	ReasonFailed        = "lookup failed"
	ReasonLimit         = channel.ReasonLimit
	ReasonInvalid       = "invalid request"
	maxRecordedNameSize = 256
)

// Event is one lookup in dns_status.
type Event struct {
	channel.EventHead
	Name       string `json:"name"`
	Family     string `json:"family,omitempty" jsonschema:"any, ipv4 or ipv6; empty when the request carried no valid family"`
	Result     string `json:"result" jsonschema:"resolved, not_found, failed or denied"`
	Reason     string `json:"reason"`
	Addresses  *int   `json:"addresses,omitempty" jsonschema:"number of addresses resolved; only when resolved. The addresses themselves are not recorded"`
	DurationMS int64  `json:"duration_ms"`
}

// Status is the output of dns_status.
type Status struct {
	State string `json:"state"`
	channel.Recent[Event]
}

// StatusInput is the input of dns_status.
type StatusInput = channel.PageInput

// outcome is how one lookup ended.
type outcome struct {
	family, result, reason string
	addresses              int
}

// familyName names the family digit of the preload protocol; "" for anything else.
func familyName(digit string) string {
	switch digit {
	case "0":
		return "any"
	case "4":
		return "ipv4"
	case "6":
		return "ipv6"
	}
	return ""
}

// Gateway resolves the target's lookups on the bridge's network and keeps their recent results for
// the bridge's dns_status tool.
type Gateway struct {
	resolver resolver
	history  channel.History[Event]
	peer     channel.Peer
}

// RegisterGateway enables DNS resolution on the connecting machine. This does not
// grant outbound TCP access; HTTP proxy destination rules still apply separately.
func RegisterGateway(opt *channel.Options) *Gateway {
	g := &Gateway{resolver: net.DefaultResolver}
	g.register(opt)
	return g
}

func (g *Gateway) register(opt *channel.Options) {
	opt.Enable(channel.RemoteDNS)
	opt.OnAttach(g.peer.Attach)
	// A lookup refused at the stream limit, on either side, is logged and recorded.
	opt.OnReport(g.report)
	opt.Handle(channel.KindDNS, g.handle)
}

func (g *Gateway) report(kind, side string, f channel.Frame) {
	if kind == "limit" && f.Kind == channel.KindDNS {
		log.Printf("remote-dns: lookup of %q refused: %s on the %s", f.Host, channel.ReasonLimit, side)
		g.record(f.Host, outcome{result: ResultDenied, reason: ReasonLimit}, 0)
	}
}

func (g *Gateway) handle(ctx context.Context, in *channel.Incoming) {
	if !channel.ValidDestination(in.Host, in.Port) || in.Port != 53 || in.Forward != 0 {
		in.Reject(channel.CodeNotAllowed)
		g.record(in.Host, outcome{result: ResultDenied, reason: ReasonInvalid}, 0)
		return
	}
	c, err := in.Accept()
	if err != nil {
		return
	}
	defer c.Close()
	start := time.Now()
	c.SetDeadline(start.Add(timeout))
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	g.record(in.Host, serve(ctx, c, in.Host, g.resolver), time.Since(start))
}

func (g *Gateway) record(name string, o outcome, d time.Duration) {
	name = strings.ToValidUTF8(name, "?")
	if len(name) > maxRecordedNameSize {
		name = name[:maxRecordedNameSize]
		name = strings.ToValidUTF8(name, "")
	}
	g.history.Add(func(seq uint64) Event {
		e := Event{EventHead: channel.NewEventHead(seq), Name: name, Family: o.family, Result: o.result, Reason: o.reason, DurationMS: d.Milliseconds()}
		if o.result == ResultResolved {
			n := o.addresses
			e.Addresses = &n
		}
		return e
	})
}

// Status returns the state of the session and the lookups after in.AfterSeq.
func (g *Gateway) Status(in StatusInput) (Status, error) {
	state, recent, err := channel.Snapshot(&g.history, &g.peer, in)
	return Status{State: state, Recent: recent}, err
}

type resolver interface {
	LookupIP(context.Context, string, string) ([]net.IP, error)
	LookupCNAME(context.Context, string) (string, error)
}

func serve(ctx context.Context, c net.Conn, host string, r resolver) outcome {
	line, err := bufio.NewReader(io.LimitReader(c, 8)).ReadString('\n')
	if err != nil {
		return outcome{result: ResultDenied, reason: ReasonInvalid}
	}
	network := map[string]string{"0\n": "ip", "4\n": "ip4", "6\n": "ip6"}[line]
	if network == "" {
		io.WriteString(c, "ERR FAMILY\n")
		return outcome{result: ResultDenied, reason: ReasonInvalid}
	}
	o := outcome{family: familyName(strings.TrimSuffix(line, "\n"))}
	ips, err := r.LookupIP(ctx, network, host)
	if err != nil {
		code := "AGAIN"
		o.result, o.reason = ResultFailed, ReasonFailed
		if e, ok := err.(*net.DNSError); ok && e.IsNotFound {
			code = "NONAME"
			o.result, o.reason = ResultNotFound, ReasonNotFound
		} else if ctx.Err() == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
			o.reason = ReasonTimeout
		}
		fmt.Fprintf(c, "ERR %s\n", code)
		return o
	}
	canonical := host
	if cname, err := r.LookupCNAME(ctx, host); err == nil && channel.ValidDestination(cname, 53) {
		canonical = cname
	}
	canonical = strings.TrimSuffix(canonical, ".")
	seen := map[string]bool{}
	lines := []string{}
	for _, ip := range ips {
		if len(lines) == 64 {
			break
		}
		s := ip.String()
		if seen[s] || ip.To16() == nil {
			continue
		}
		seen[s] = true
		family := 6
		if ip.To4() != nil {
			family = 4
		}
		lines = append(lines, fmt.Sprintf("%d %s\n", family, s))
	}
	if len(lines) == 0 {
		io.WriteString(c, "ERR NONAME\n")
		o.result, o.reason = ResultNotFound, ReasonNotFound
		return o
	}
	fmt.Fprintf(c, "OK %d %s\n%s", len(lines), canonical, strings.Join(lines, ""))
	o.result, o.reason, o.addresses = ResultResolved, ReasonResolved, len(lines)
	return o
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}
