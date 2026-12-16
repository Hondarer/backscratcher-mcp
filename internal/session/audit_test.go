package session

import (
	"path/filepath"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A session records its name, the answer to a confirmation that session approve gave, and not the
// calls it only relays.
func TestSessionAuditRecordsApproval(t *testing.T) {
	shortDir(t)
	base := filepath.Join(t.TempDir(), "bridge-audit.log")
	al, err := audit.OpenLocal(base, 0, "session", "aud", "target", "test")
	if err != nil {
		t.Fatal(err)
	}
	startServe(t, serveOptions{Name: "aud", Mode: "detached", Bridge: bridge.Options{Audit: al}, Remote: backscratcher(t, policy.Options{Confirm: "fs_remove"})})
	term, _, _ := runApprove(t, "aud")
	cs := client(t, "aud", nil)
	f, call := removable(t)
	result := make(chan bool, 1)
	go func() { _, ok := removeCall(t, cs, call); result <- ok }()
	term.answer(t, 1, "y")
	if !<-result || exists(f) {
		t.Fatal("approved call failed")
	}
	records := testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, base))
	var confirms int
	for _, r := range records {
		switch r["operation"] {
		case "confirm":
			confirms++
			if r["session"] != "aud" || r["result"].(map[string]any)["action"] != "accept" {
				t.Errorf("confirm record = %v", r)
			}
		case "fs_remove":
			t.Errorf("a relayed call was recorded: %v", r)
		}
	}
	if confirms != 1 {
		t.Errorf("%d confirm records in %v", confirms, records)
	}
}
