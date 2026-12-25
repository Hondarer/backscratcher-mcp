package tools

import (
	"context"
	"strings"
	"testing"
)

// An unknown state is an error that names the known ones, not an empty list.
func TestSvcListUnknownState(t *testing.T) {
	for _, state := range []string{"runing", "Running", "active"} {
		_, _, err := logDeps().svcList(context.Background(), nil, SvcListInput{State: state})
		if err == nil || !strings.Contains(err.Error(), state) || !strings.Contains(err.Error(), "running, stopped, failed, starting, stopping, paused, all") {
			t.Errorf("state %q: %v", state, err)
		}
	}
	for _, state := range append(svcListStates, "") {
		// Listing may fail here (no systemd, no access); the value itself must be accepted.
		if _, _, err := logDeps().svcList(context.Background(), nil, SvcListInput{State: state}); err != nil && strings.Contains(err.Error(), "unknown state") {
			t.Errorf("state %q: %v", state, err)
		}
	}
}
