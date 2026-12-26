package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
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

// windowsTestServicePrefix is the name prefix of services this test registers.
// Leftovers (a failed or interrupted run) are removed before and after the test.
const windowsTestServicePrefix = "backscratcher-test-"

// The service accepts the stop and stays in STOP_PENDING for this long, so a
// svc_control stop with wait_sec 1 returns in_progress.
const windowsTestServiceStopDelay = 10 * time.Second

// slowStopService is the body of the test-only service. The Service Control
// Manager runs this test binary with windowsTestServiceArg.
type slowStopService struct{}

func (slowStopService) Execute(_ []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}
	changes <- svc.Status{State: svc.Running, Accepts: accepts}
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			// WaitHint is longer than the delay so the service control manager
			// does not treat the pending stop as a hung service.
			pending := svc.Status{
				State:      svc.StopPending,
				CheckPoint: 1,
				WaitHint:   uint32((windowsTestServiceStopDelay + 10*time.Second) / time.Millisecond),
			}
			changes <- pending
			timer := time.NewTimer(windowsTestServiceStopDelay)
			for {
				select {
				case <-timer.C:
					return false, 0
				case req := <-r:
					if req.Cmd == svc.Interrogate {
						changes <- pending
					}
				}
			}
		}
	}
	return false, 0
}

// The other bodies of the test-only service, selected by the argument after the service name.
const (
	windowsTestServiceFails = "fails" // ends while it starts, with windowsTestServiceExitCode
	windowsTestServiceOnce  = "once"  // runs, and ends by itself without an error

	windowsTestServiceExitCode = 42
)

type endingService struct{ fails bool }

func (s endingService) Execute(_ []string, _ <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	if s.fails {
		return true, windowsTestServiceExitCode
	}
	changes <- svc.Status{State: svc.Running}
	return false, 0
}

func runWindowsTestService(args []string) int {
	if len(args) < 3 || args[2] == "" {
		fmt.Fprintln(os.Stderr, "backscratcher test service: service name is required")
		return 1
	}
	var body svc.Handler = slowStopService{}
	if len(args) > 3 {
		body = endingService{fails: args[3] == windowsTestServiceFails}
	}
	if err := svc.Run(args[2], body); err != nil {
		fmt.Fprintf(os.Stderr, "backscratcher test service: %v\n", err)
		return 1
	}
	return 0
}

// registerWindowsTestService registers this test binary as a demand-start service with the given
// further arguments, removes it when the test ends, and returns its name. The test is skipped
// unless BACKSCRATCHER_TEST_WINDOWS_SERVICE=1, because registering a service needs an
// administrator. The skip happens before any service is opened or created.
func registerWindowsTestService(t *testing.T, args ...string) string {
	t.Helper()
	if os.Getenv("BACKSCRATCHER_TEST_WINDOWS_SERVICE") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_WINDOWS_SERVICE=1 to register a test service")
	}
	m, err := mgr.Connect()
	if err != nil {
		t.Fatalf("connect service control manager: %v", err)
	}
	defer m.Disconnect()
	if err := removeWindowsTestServices(m); err != nil {
		t.Fatalf("remove leftover services: %v", err)
	}

	name := fmt.Sprintf("%s%d", windowsTestServicePrefix, os.Getpid())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe = strings.TrimPrefix(exe, `\\?\`)
	t.Logf("service %s binary %s", name, exe)
	createWindowsTestService(t, m, name, exe, args...)
	// Cleanup runs after this function returns. Connect again there: the Mgr
	// opened above is closed by the deferred Disconnect first.
	t.Cleanup(func() {
		cm, err := mgr.Connect()
		if err != nil {
			t.Errorf("cleanup: connect service control manager: %v", err)
			return
		}
		defer cm.Disconnect()
		// DeleteService drops the entry only after the last handle closes, so
		// poll until the prefix is gone.
		deadline := time.Now().Add(30 * time.Second)
		var removeErr error
		for {
			removeErr = removeWindowsTestServices(cm)
			left, err := windowsTestServiceNames(cm)
			if err != nil {
				t.Errorf("cleanup: list services: %v", err)
				return
			}
			if len(left) == 0 {
				return
			}
			if !time.Now().Before(deadline) {
				if removeErr != nil {
					t.Errorf("cleanup: remove services: %v", removeErr)
				}
				t.Errorf("services still registered: %s", strings.Join(left, ", "))
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
	})
	return name
}

// A service that ends instead of running ends the wait of a start at once.
func TestSvcControlWindowsServiceEnds(t *testing.T) {
	const waitSec = 25
	ctx := context.Background()
	t.Run("fails", func(t *testing.T) {
		name := registerWindowsTestService(t, windowsTestServiceFails)
		d := newSessionEnvDeps(t)
		for _, action := range []string{"start", "restart"} {
			begin := time.Now()
			_, out, err := d.svcControl(ctx, nil, SvcControlInput{Name: name, Action: action, WaitSec: waitSec})
			t.Logf("%s after %v: in_progress=%v err=%v", action, time.Since(begin), out.InProgress, err)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("service-specific exit code %d", windowsTestServiceExitCode)) || time.Since(begin) > waitSec*time.Second/2 {
				t.Errorf("%s: in_progress=%v err=%v after %v", action, out.InProgress, err, time.Since(begin))
			}
		}
		if got := waitReportedServiceState(t, d, name, "stopped", 30*time.Second).Properties["ServiceSpecificExitCode"]; got != fmt.Sprint(windowsTestServiceExitCode) {
			t.Errorf("ServiceSpecificExitCode %q, want %d", got, windowsTestServiceExitCode)
		}
	})
	t.Run("once", func(t *testing.T) {
		name := registerWindowsTestService(t, windowsTestServiceOnce)
		d := newSessionEnvDeps(t)
		begin := time.Now()
		_, out, err := d.svcControl(ctx, nil, SvcControlInput{Name: name, Action: "start", WaitSec: waitSec})
		t.Logf("start after %v: in_progress=%v err=%v", time.Since(begin), out.InProgress, err)
		if err != nil || out.InProgress || time.Since(begin) > waitSec*time.Second/2 {
			t.Errorf("start: in_progress=%v err=%v after %v", out.InProgress, err, time.Since(begin))
		}
		waitReportedServiceState(t, d, name, "stopped", 30*time.Second)
	})
}

// A service that takes windowsTestServiceStopDelay to stop runs out of wait_sec.
func TestSvcControlWindowsServiceTimeout(t *testing.T) {
	name := registerWindowsTestService(t)
	m, err := mgr.Connect()
	if err != nil {
		t.Fatalf("connect service control manager: %v", err)
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		t.Fatalf("open %s: %v", name, err)
	}
	defer s.Close()
	if err := s.Start(); err != nil {
		t.Fatalf("start %s: %v", name, err)
	}
	d := newSessionEnvDeps(t)
	running := waitReportedServiceState(t, d, name, "running", 30*time.Second)
	if running.Service.StartMode != "manual" {
		t.Errorf("start mode %q, want manual", running.Service.StartMode)
	}

	started := time.Now()
	_, out, err := d.svcControl(context.Background(), nil, SvcControlInput{Name: name, Action: "stop", WaitSec: 1})
	elapsed := time.Since(started)
	state := ""
	if out.Service != nil {
		state = out.Service.State
	}
	t.Logf("stop after %s: in_progress=%v state=%q err=%v", elapsed, out.InProgress, state, err)
	if err != nil || !out.InProgress || state != "stopping" {
		t.Fatalf("stop with wait_sec 1: in_progress=%v state=%q err=%v", out.InProgress, state, err)
	}
	// A start while the service stops starts nothing, which is an error once it has stopped.
	_, out, err = d.svcControl(context.Background(), nil, SvcControlInput{Name: name, Action: "start", WaitSec: 25})
	t.Logf("start while stopping: in_progress=%v err=%v", out.InProgress, err)
	if err == nil || !strings.Contains(err.Error(), "was not started") {
		t.Errorf("start while stopping: in_progress=%v err=%v", out.InProgress, err)
	}
	// svc_control rejects action "status"; looking at a service is svc_status.
	waitReportedServiceState(t, d, name, "stopped", 30*time.Second)

	// A restart that runs out of time while the service stops is an error: nothing starts it later.
	if err := s.Start(); err != nil {
		t.Fatalf("start %s again: %v", name, err)
	}
	waitReportedServiceState(t, d, name, "running", 30*time.Second)
	_, out, err = d.svcControl(context.Background(), nil, SvcControlInput{Name: name, Action: "restart", WaitSec: 1})
	t.Logf("restart: in_progress=%v err=%v", out.InProgress, err)
	if err == nil || !strings.Contains(err.Error(), "was not started") {
		t.Errorf("restart with wait_sec 1: in_progress=%v err=%v", out.InProgress, err)
	}
	waitReportedServiceState(t, d, name, "stopped", 30*time.Second)
}

func createWindowsTestService(t *testing.T, m *mgr.Mgr, name, exe string, args ...string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var err error
	for {
		var s *mgr.Service
		s, err = m.CreateService(name, exe, mgr.Config{
			StartType:   mgr.StartManual,
			DisplayName: name,
			Description: "temporary service created by the tests of svc_control",
		}, append([]string{windowsTestServiceArg, name}, args...)...)
		if err == nil {
			s.Close()
			return
		}
		if !errors.Is(err, windows.ERROR_SERVICE_EXISTS) && !errors.Is(err, windows.ERROR_SERVICE_MARKED_FOR_DELETE) {
			t.Fatalf("create service %s: %v", name, err)
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("create service %s: %v", name, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func removeWindowsTestServices(m *mgr.Mgr) error {
	names, err := windowsTestServiceNames(m)
	if err != nil {
		return err
	}
	var errs []error
	for _, name := range names {
		if err := stopAndDeleteWindowsTestService(m, name); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func windowsTestServiceNames(m *mgr.Mgr) ([]string, error) {
	all, err := m.ListServices()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, name := range all {
		if strings.HasPrefix(name, windowsTestServicePrefix) {
			names = append(names, name)
		}
	}
	return names, nil
}

func stopAndDeleteWindowsTestService(m *mgr.Mgr, name string) (err error) {
	s, err := m.OpenService(name)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) || errors.Is(err, windows.ERROR_SERVICE_MARKED_FOR_DELETE) {
			return nil
		}
		return fmt.Errorf("open %s: %w", name, err)
	}
	defer s.Close()
	defer func() {
		if delErr := s.Delete(); delErr != nil && !errors.Is(delErr, windows.ERROR_SERVICE_MARKED_FOR_DELETE) {
			err = errors.Join(err, fmt.Errorf("delete %s: %w", name, delErr))
		}
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		st, qerr := s.Query()
		if qerr != nil {
			return fmt.Errorf("query %s: %w", name, qerr)
		}
		if st.State == svc.Stopped {
			return nil
		}
		if st.State != svc.StopPending {
			if _, cerr := s.Control(svc.Stop); cerr != nil && !errors.Is(cerr, windows.ERROR_SERVICE_NOT_ACTIVE) && !errors.Is(cerr, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) {
				return fmt.Errorf("stop %s: %w", name, cerr)
			}
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("stop %s: still state %d", name, st.State)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// waitReportedServiceState polls svc_status. Queries go to the service control
// manager, so the interval matches waitServiceState instead of testutil.WaitFor.
func waitReportedServiceState(t *testing.T, d *Deps, name, want string, timeout time.Duration) SvcStatusOutput {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		_, out, err := d.svcStatus(context.Background(), nil, SvcStatusInput{Name: name})
		if err == nil && out.Service.State == want {
			return out
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("service %s: state %+v, err %v; want %s", name, out.Service, err, want)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
