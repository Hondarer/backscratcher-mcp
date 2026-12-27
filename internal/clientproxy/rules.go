package clientproxy

import (
	"log"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// Rules is a snapshot of session-local proxy destination rules.
type Rules struct {
	Revision   uint64   `json:"rules_revision"`
	AllowHosts []string `json:"allow_hosts"`
	DenyHosts  []string `json:"deny_hosts"`
	// DenyPrivate reports --proxy-deny-private. Its ranges are part of deny_hosts and stay
	// enforced after proxy_rules_update replaces the dynamic lists.
	DenyPrivate bool `json:"deny_private,omitempty" jsonschema:"--proxy-deny-private is on; loopback, link-local, private and unspecified addresses stay denied, including after proxy_rules_update"`
	// DenyUnresolved reports --proxy-deny-unresolved. It stays in force after proxy_rules_update.
	DenyUnresolved bool `json:"deny_unresolved,omitempty" jsonschema:"--proxy-deny-unresolved is on; a destination name that cannot be resolved locally is refused when the request goes through an upstream proxy and a deny range is set, including after proxy_rules_update"`
}

// UpdateRulesInput replaces both lists, conditional on the current revision.
type UpdateRulesInput struct {
	ExpectedRevision uint64   `json:"expected_revision" jsonschema:"rules_revision from proxy_status; stale revisions are rejected"`
	AllowHosts       []string `json:"allow_hosts" jsonschema:"complete replacement allowlist; empty denies all new destinations"`
	DenyHosts        []string `json:"deny_hosts" jsonschema:"complete replacement denylist; deny takes precedence over allow"`
}

type ruleSet struct {
	revision uint64
	allow    policy.HostRules
	deny     policy.HostRules
}

func parseRules(allow, deny []string) (*ruleSet, error) {
	a, err := policy.ParseHostRules("--proxy-allow-host", allow, false)
	if err != nil {
		return nil, err
	}
	d, err := policy.ParseHostRules("--proxy-deny-host", deny, false)
	if err != nil {
		return nil, err
	}
	return &ruleSet{allow: a, deny: d}, nil
}

// snapshot reports the rules that are enforced. pinned deny ranges (from --proxy-deny-private)
// are included in deny_hosts even though proxy_rules_update does not store them.
func (g *Gateway) snapshot(r *ruleSet) Rules {
	deny := g.effectiveDeny(r.deny)
	return Rules{Revision: r.revision, AllowHosts: r.allow.Specs(), DenyHosts: deny.Specs(), DenyPrivate: !g.pinnedDeny.Empty(), DenyUnresolved: g.denyUnresolved}
}

// UpdateRules validates before atomically replacing the rules.
// Plain HTTP streams idle between requests are closed. A request in progress and a CONNECT
// tunnel stay open; a later plain HTTP request on a stream that stays open is checked again.
// The bridge decides whether to expose this method over MCP.
func (g *Gateway) UpdateRules(in UpdateRulesInput) (Rules, error) {
	next, err := parseRules(in.AllowHosts, in.DenyHosts)
	if err != nil {
		return Rules{}, err
	}
	// Specs echoed from proxy_status include the pinned private ranges. Drop them here so
	// they are not stored twice; effectiveDeny adds them back for every check and for status.
	next.deny = next.deny.Without(g.pinnedDeny)
	current := g.rules.Load()
	if current.revision != in.ExpectedRevision {
		return Rules{}, failure.Errorf(failure.Unknown, "proxy rules changed: expected revision %d, current revision %d; read proxy_status before retrying", in.ExpectedRevision, current.revision)
	}
	next.revision = current.revision + 1
	if !g.rules.CompareAndSwap(current, next) {
		return Rules{}, failure.Errorf(failure.Unknown, "proxy rules changed concurrently; read proxy_status before retrying")
	}
	g.closeIdlePlain()
	enforced := g.effectiveDeny(next.deny)
	log.Printf("proxy rules updated: revision=%d allow_hosts=%q deny_hosts=%q", next.revision, next.allow.Specs(), enforced.Specs())
	return g.snapshot(next), nil
}
