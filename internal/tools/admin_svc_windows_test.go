package tools

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// A service that does not reach the state in time is in progress, not an error.
func TestWaitServiceStateInProgress(t *testing.T) {
	m, err := connectSCM()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Disconnect()
	s, err := openService(m, "EventLog", windows.SERVICE_QUERY_STATUS)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := waitServiceState(context.Background(), s, svc.Stopped, 0); !errors.Is(err, errInProgress) {
		t.Errorf("err = %v, want errInProgress", err)
	}
}

func TestSvcControlActionsWindows(t *testing.T) {
	d := newSessionEnvDeps(t)
	if _, _, err := d.svcControl(context.Background(), nil, SvcControlInput{Name: "EventLog", Action: "reload"}); err == nil || !strings.Contains(err.Error(), "pause, continue") {
		t.Errorf("reload on Windows: %v", err)
	}
	// pause needs a running service that accepts it; a stopped one is an error (without elevation,
	// opening it for pause is refused first).
	all, err := listServices(context.Background(), d, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range all {
		if s.State == "stopped" {
			if _, _, err := d.svcControl(context.Background(), nil, SvcControlInput{Name: s.Name, Action: "pause", WaitSec: 1}); err == nil || !strings.HasPrefix(err.Error(), "pause "+s.Name) && !strings.Contains(err.Error(), "access denied") {
				t.Errorf("pause of stopped %s: %v", s.Name, err)
			}
			return
		}
	}
	t.Skip("no stopped service")
}
