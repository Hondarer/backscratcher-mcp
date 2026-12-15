package remotedns

import (
	"bytes"
	"testing"
)

func TestWriteCleanupResult(t *testing.T) {
	var b bytes.Buffer
	writeCleanupResult(&b, nil, nil)
	if b.String() != "nothing to clean up\n" {
		t.Fatalf("nothing: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, []string{"removed stale NRPT rule {A}", "removed stale volatile DnsPolicyConfig key"}, nil)
	const wantChanges = "removed stale NRPT rule {A}\nremoved stale volatile DnsPolicyConfig key\n"
	if b.String() != wantChanges {
		t.Fatalf("changes: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, nil, []keptRule{{Name: "{AABBCCDD-0000-4000-8000-000000000001}", PID: 42}})
	const wantLeft = "rule {AABBCCDD-0000-4000-8000-000000000001} is in use by backscratcher (pid 42); left in place\n"
	if b.String() != wantLeft {
		t.Fatalf("left: %q", b.String())
	}
	b.Reset()
	writeCleanupResult(&b, []string{"removed stale loopback default route"}, []keptRule{{Name: "{R}", PID: 7}})
	const wantBoth = "removed stale loopback default route\nrule {R} is in use by backscratcher (pid 7); left in place\n"
	if b.String() != wantBoth {
		t.Fatalf("both: %q", b.String())
	}
}
