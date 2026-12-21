package clientproxy

import (
	"net"
	"sync/atomic"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// scriptLookup makes policy.LookupIP answer from answers in order (the last answer repeats) and
// returns the number of calls.
func scriptLookup(t *testing.T, answers ...[]net.IP) *atomic.Int32 {
	t.Helper()
	var calls atomic.Int32
	orig := policy.LookupIP
	policy.LookupIP = func(string) ([]net.IP, error) {
		n := int(calls.Add(1)) - 1
		return answers[min(n, len(answers)-1)], nil
	}
	t.Cleanup(func() { policy.LookupIP = orig })
	return &calls
}

func TestOneDecisionResolvesTheNameOnce(t *testing.T) {
	// Deny 10.0.0.0/8, allow 192.0.2.0/24. The first answer is allowed; a second lookup would
	// answer an address that only the deny range contains.
	first, second := []net.IP{net.ParseIP("192.0.2.1")}, []net.IP{net.ParseIP("10.0.0.1")}
	g, err := NewGateway([]string{"192.0.2.0/24"}, []string{"10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("allowed", func(t *testing.T) {
		calls := scriptLookup(t, first, second)
		if !g.allowed("rebind.example", 443) {
			t.Error("the deny and allow checks saw different addresses")
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("lookups = %d, want 1", n)
		}
	})
	t.Run("allowed, then the unresolved-name check", func(t *testing.T) {
		calls := scriptLookup(t, first, second)
		if reason, deny := g.denyReused("rebind.example", 443); deny {
			t.Errorf("denyReused refused: %q", reason)
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("lookups = %d, want 1 for allow, deny and unresolved checks together", n)
		}
	})
	t.Run("the deny check sees the answer the allow check sees", func(t *testing.T) {
		// The first answer is in the deny range: the name is refused, as the allow rule alone
		// would not have permitted it either way.
		calls := scriptLookup(t, second, first)
		if g.allowed("rebind.example", 443) {
			t.Error("allowed although the resolved address is in the deny range")
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("lookups = %d, want 1", n)
		}
	})
	t.Run("each decision resolves again", func(t *testing.T) {
		calls := scriptLookup(t, first, second)
		if !g.allowed("rebind.example", 443) {
			t.Error("first decision was refused")
		}
		if g.allowed("rebind.example", 443) {
			t.Error("second decision reused the first answer")
		}
		if n := calls.Load(); n != 2 {
			t.Errorf("lookups = %d, want 2 (nothing is kept across decisions)", n)
		}
	})
	t.Run("no lookup for a literal address", func(t *testing.T) {
		calls := scriptLookup(t, first)
		if !g.allowed("192.0.2.9", 443) {
			t.Error("literal address in the allow range was refused")
		}
		if n := calls.Load(); n != 0 {
			t.Errorf("lookups = %d, want 0", n)
		}
	})
}
