// Package forward implements TCP port forwarding over the client channel.
//
// Local forwards and SOCKS5 listen on the bridge and connect from the target; remote forwards
// listen on the target and connect from the bridge directly, without internet proxies. Both
// sides listen on loopback only. The bridge requests directions with its forward options and
// the target permits them with --permit-forward-local and --permit-forward-remote; the channel
// negotiation rejects a request the target does not permit. The target applies --allow-host
// to the destinations it connects to and records listeners and connections in its audit log.
package forward

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Directions.
const (
	Local  = "local"
	Remote = "remote"
	SOCKS  = "socks"
)

// Spec is a forward definition: Bind:Port listens and Host:HostPort is the destination (empty for SOCKS).
type Spec struct {
	Direction string
	Bind      string
	Port      int
	Host      string
	HostPort  int
}

// ParseSpec parses [BIND:]PORT:HOST:HOSTPORT for local and remote forwards, or [BIND:]PORT for SOCKS.
// BIND is 127.0.0.1 (default) or [::1]; an IPv6 HOST is bracketed.
func ParseSpec(direction, v string) (Spec, error) {
	fields, err := splitFields(v)
	bad := func(reason string) (Spec, error) {
		return Spec{}, fmt.Errorf("invalid --forward-%s %q: %s", direction, v, reason)
	}
	if err != nil {
		return bad(err.Error())
	}
	want := 3
	if direction == SOCKS {
		want = 1
	}
	if len(fields) != want && len(fields) != want+1 {
		if direction == SOCKS {
			return bad("want [BIND:]PORT")
		}
		return bad("want [BIND:]PORT:HOST:HOSTPORT")
	}
	s := Spec{Direction: direction, Bind: "127.0.0.1"}
	if len(fields) == want+1 {
		if s.Bind, err = listenAddress(fields[0]); err != nil {
			return bad(err.Error())
		}
		fields = fields[1:]
	}
	if s.Port, err = parsePort(fields[0], true); err != nil {
		return bad(err.Error())
	}
	if direction == SOCKS {
		return s, nil
	}
	if s.Host, err = parseHost(fields[1]); err != nil {
		return bad(err.Error())
	}
	if s.HostPort, err = parsePort(fields[2], false); err != nil {
		return bad(err.Error())
	}
	return s, nil
}

// splitFields splits on colons, keeping bracketed IPv6 addresses whole.
func splitFields(v string) ([]string, error) {
	var out []string
	for {
		if strings.HasPrefix(v, "[") {
			i := strings.IndexByte(v, ']')
			if i < 0 {
				return nil, errors.New("unclosed [")
			}
			out = append(out, v[:i+1])
			v = v[i+1:]
			if v == "" {
				return out, nil
			}
			if v[0] != ':' {
				return nil, errors.New("expected : after ]")
			}
			v = v[1:]
			continue
		}
		f, rest, found := strings.Cut(v, ":")
		out = append(out, f)
		if !found {
			return out, nil
		}
		v = rest
	}
}

// listenAddress accepts the loopback addresses forwards may listen on.
func listenAddress(v string) (string, error) {
	switch v {
	case "", "127.0.0.1":
		return "127.0.0.1", nil
	case "::1", "[::1]":
		return "::1", nil
	}
	return "", failure.Errorf(failure.Invalid, "listen address %q is not 127.0.0.1 or [::1]", v)
}

func parsePort(v string, listen bool) (int, error) {
	p, err := strconv.Atoi(v)
	low := 1
	if listen {
		low = 0
	}
	if err != nil || p < low || p > 65535 {
		return 0, failure.Errorf(failure.Invalid, "invalid port %q", v)
	}
	return p, nil
}

func parseHost(v string) (string, error) {
	if strings.HasPrefix(v, "[") {
		h := strings.Trim(v, "[]")
		if ip := net.ParseIP(h); ip == nil || ip.To4() != nil {
			return "", failure.Errorf(failure.Invalid, "invalid IPv6 host %q", v)
		}
		return h, nil
	}
	if !validHost(v) || strings.Contains(v, ":") {
		return "", failure.Errorf(failure.Invalid, "invalid host %q", v)
	}
	return v, nil
}

// validHost reports whether h is a well-formed destination host without brackets.
func validHost(h string) bool {
	return channel.ValidDestination(h, 1) && !strings.ContainsAny(h, "[]")
}

// Address formats a listen address for messages and status.
func (s Spec) Address() string { return net.JoinHostPort(s.Bind, strconv.Itoa(s.Port)) }

func (s Spec) destination() string { return net.JoinHostPort(s.Host, strconv.Itoa(s.HostPort)) }

// dialFailure gives the reason recorded for a failed dial or listen.
func dialFailure(code string) string {
	_, reason := channel.Describe(code)
	return reason
}

// pipe relays a forwarded connection to its destination side b until both directions end, counts
// the bytes in t when it is set, and returns why the relay ended (see channel.Relay). Forwarded
// connections have no idle timeout; closing either connection ends both.
func pipe(a, b net.Conn, t *channel.Traffic) string {
	return channel.Relay(a, b, channel.RelayOptions{Traffic: t})
}
