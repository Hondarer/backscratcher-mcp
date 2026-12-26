package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// queryStates returns a query that reports the states one after another and then repeats the last.
func queryStates(states ...svc.Status) func() (svc.Status, error) {
	return func() (svc.Status, error) {
		st := states[0]
		if len(states) > 1 {
			states = states[1:]
		}
		return st, nil
	}
}

// A service that stops while svc_control waits for another state does not reach that state, so the
// wait ends at once with the exit code instead of running out as in progress.
func TestPollServiceState(t *testing.T) {
	const wait = 5 * time.Second
	pending := svc.Status{State: svc.StartPending}
	for _, c := range []struct {
		name string
		end  svc.Status
		want string
	}{
		{"service-specific", svc.Status{State: svc.Stopped, Win32ExitCode: uint32(windows.ERROR_SERVICE_SPECIFIC_ERROR), ServiceSpecificExitCode: 42}, "service-specific exit code 42"},
		{"win32", svc.Status{State: svc.Stopped, Win32ExitCode: uint32(windows.ERROR_PROCESS_ABORTED)}, "exit code 1067"},
		{"clean", svc.Status{State: svc.Stopped}, "exit code 0"},
	} {
		begin := time.Now()
		err := pollServiceState(context.Background(), queryStates(pending, c.end), svc.Running, wait)
		var stopped *serviceStoppedError
		if !errors.As(err, &stopped) || !strings.Contains(err.Error(), c.want) || time.Since(begin) > wait/2 {
			t.Errorf("%s: err %v after %v, want %q", c.name, err, time.Since(begin), c.want)
		}
	}
	if err := pollServiceState(context.Background(), queryStates(pending, svc.Status{State: svc.Running}), svc.Running, wait); err != nil {
		t.Errorf("running: %v", err)
	}
	if err := pollServiceState(context.Background(), queryStates(svc.Status{State: svc.StopPending}, svc.Status{State: svc.Stopped, Win32ExitCode: 5}), svc.Stopped, wait); err != nil {
		t.Errorf("stop: %v", err)
	}
	if err := pollServiceState(context.Background(), queryStates(pending), svc.Running, 0); !errors.Is(err, errInProgress) {
		t.Errorf("slow start: %v, want errInProgress", err)
	}
}

// A start whose service ends by itself without an error succeeds, like a oneshot unit of systemd.
func TestStartResult(t *testing.T) {
	clean := &serviceStoppedError{svc.Status{State: svc.Stopped}}
	failed := &serviceStoppedError{svc.Status{State: svc.Stopped, Win32ExitCode: uint32(windows.ERROR_PROCESS_ABORTED)}}
	for _, c := range []struct {
		name    string
		already bool
		err     error
		want    string
	}{
		{"running", false, nil, ""},
		{"ended without an error", false, clean, ""},
		{"failed", false, failed, "did not stay running"},
		{"stopping before the start", true, clean, "was not started"},
		{"slow", false, errInProgress, errInProgress.Error()},
	} {
		err := startResult(c.already, c.err)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}
