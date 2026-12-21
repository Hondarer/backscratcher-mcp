package bridge

import (
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
)

// A target that did not negotiate file_transfer (its fs_manifest or fs_read tool is disabled) is refused at
// startup with the reason, instead of failing transfers later.
func TestTransferInitNeedsTheFeature(t *testing.T) {
	err := (&transfer{}).init(nil)
	if err == nil {
		t.Fatal("a session without a channel was accepted")
	}
	for _, want := range []string{channel.FileTransfer, "fs_manifest and fs_read tools must both be enabled", "--no-transfer"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
