package channel

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// expectHello validates a hello frame read during negotiation.
func expectHello(f frame) (Frame, error) {
	var out Frame
	if f.typ != frameHello {
		return out, errors.New("peer did not send channel hello")
	}
	out, err := decodeJSON(f)
	if err != nil {
		return out, errors.New("peer did not send channel hello")
	}
	if out.Version != version {
		return out, fmt.Errorf("unsupported channel version %d; update backscratcher on both ends", out.Version)
	}
	for _, name := range out.Features {
		if name != RemoteDNS && name != HTTPProxy && name != ForwardLocal && name != ForwardRemote && name != FileTransfer {
			return out, fmt.Errorf("unknown channel feature %q; update backscratcher on both ends", name)
		}
	}
	return out, nil
}

// match applies the request/permit rules; HTTP proxy and remote DNS must be enabled on both ends.
func match(requested, permitted []string, bridge bool) error {
	req, perm := set(requested), set(permitted)
	type rule struct{ feature, bridgeMsg, targetMsg string }
	for _, r := range []rule{
		{RemoteDNS, "target does not enable remote DNS; start both ends with --remote-dns", "bridge requested remote DNS, which requires --remote-dns"},
		{HTTPProxy, "target does not enable the HTTP proxy; start backscratcher --mcp with --permit-proxy", "bridge requested the HTTP proxy, which requires --permit-proxy"},
		{ForwardLocal, "target does not permit local forwarding; start backscratcher --mcp with --permit-forward-local", "bridge requested local forwarding, which requires --permit-forward-local"},
		{ForwardRemote, "target does not permit remote forwarding; start backscratcher --mcp with --permit-forward-remote", "bridge requested remote forwarding, which requires --permit-forward-remote"},
	} {
		if req[r.feature] && !perm[r.feature] {
			if bridge {
				return errors.New(r.bridgeMsg)
			}
			return errors.New(r.targetMsg)
		}
	}
	if perm[RemoteDNS] && !req[RemoteDNS] {
		return errors.New("target requires remote DNS; start the bridge with --remote-dns")
	}
	if perm[HTTPProxy] && !req[HTTPProxy] {
		if bridge {
			return errors.New("target requires the HTTP proxy (--permit-proxy); start the bridge with --proxy")
		}
		return errors.New("bridge did not enable the HTTP proxy (--proxy) required by --permit-proxy")
	}
	return nil
}

func set(names []string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

// peeked replays the first message read while checking for a channel hello.
type peeked struct {
	mcp.Connection
	mu    sync.Mutex
	first jsonrpc.Message
	err   error
}

func (p *peeked) Read(ctx context.Context) (jsonrpc.Message, error) {
	p.mu.Lock()
	m, err := p.first, p.err
	p.first, p.err = nil, nil
	p.mu.Unlock()
	if m != nil || err != nil {
		return m, err
	}
	return p.Connection.Read(ctx)
}
