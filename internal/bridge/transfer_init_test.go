package bridge

import (
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
)

// A target that did not negotiate file_transfer (another release, or no files tools) is refused at
// startup with the reason, instead of failing transfers later.
func TestTransferInitNeedsTheFeature(t *testing.T) {
	err := (&transfer{}).init(nil)
	if err == nil {
		t.Fatal("a session without a channel was accepted")
	}
	for _, want := range []string{channel.FileTransfer, "update backscratcher on both", "--no-transfer"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
