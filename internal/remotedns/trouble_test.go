package remotedns

import (
	"context"
	"strings"
	"testing"
)

// A lookup the bridge cannot answer is reported to the function set with SetTrouble.
func TestTroubleOnFailedLookup(t *testing.T) {
	tg := newTarget()
	var got []string
	tg.SetTrouble(func(s string) { got = append(got, s) })
	if _, err := tg.ask(context.Background(), "4", "example.com"); err == nil {
		t.Fatal("a lookup without a bridge succeeded")
	}
	if len(got) != 1 || !strings.Contains(got[0], ReasonFailed) {
		t.Errorf("trouble = %v", got)
	}
}
