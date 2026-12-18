package remotedns

import (
	"bytes"
	"testing"
)

func TestWriteCleanupResult(t *testing.T) {
	var b bytes.Buffer
	writeCleanupResult(&b, "rule", nil, nil)
	if b.String() != "nothing to clean up\n" {
		t.Fatalf("nothing: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, "rule", []string{"removed stale NRPT rule {A}", "removed stale volatile DnsPolicyConfig key"}, nil)
	const wantChanges = "removed stale NRPT rule {A}\nremoved stale volatile DnsPolicyConfig key\n"
	if b.String() != wantChanges {
		t.Fatalf("changes: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, "rule", nil, []keptRule{{Name: "{AABBCCDD-0000-4000-8000-000000000001}", PID: 42}})
	const wantLeft = "rule {AABBCCDD-0000-4000-8000-000000000001} is in use by backscratcher (pid 42); left in place\n"
	if b.String() != wantLeft {
		t.Fatalf("left: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, "rule", []string{"removed stale loopback default route"}, []keptRule{{Name: "{R}", PID: 7}})
	const wantBoth = "removed stale loopback default route\nrule {R} is in use by backscratcher (pid 7); left in place\n"
	if b.String() != wantBoth {
		t.Fatalf("both: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, "state file", nil, []keptRule{{Name: "/run/backscratcher/resolv-9.json", PID: 9}})
	const wantLinux = "state file /run/backscratcher/resolv-9.json is in use by backscratcher (pid 9); left in place\n"
	if b.String() != wantLinux {
		t.Fatalf("linux left: %q", b.String())
	}
}
