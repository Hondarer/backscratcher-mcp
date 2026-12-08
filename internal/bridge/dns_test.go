package bridge

import (
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// dns_status exists only when the bridge has --remote-dns, and so does its line in the instructions.
func TestDNSStatusExposure(t *testing.T) {
	for _, on := range []bool{false, true} {
		cs, err := connectForward(t, false, false, Options{RemoteDNS: on})
		if err != nil {
			t.Fatal(err)
		}
		if has := slices.Contains(testutil.ToolNames(t, cs), "dns_status"); has != on {
			t.Errorf("remote-dns %v: dns_status listed %v", on, has)
		}
		if has := strings.Contains(cs.InitializeResult().Instructions, "dns_status"); has != on {
			t.Errorf("remote-dns %v: instructions mention dns_status %v", on, has)
		}
		if on {
			st := testutil.Call[remotedns.Status](t, cs, "dns_status", nil)
			if st.State != "ready" || len(st.Events) != 0 {
				t.Errorf("status %+v", st)
			}
		}
	}
}
