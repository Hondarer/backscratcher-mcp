package tools

import (
	"cmp"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// ---- proc_kill ----

func killProcess(_ context.Context, _ *Deps, in ProcKillInput, sig string) ([]int, error) {
	if in.Sudo {
		return nil, failure.Errorf(failure.Unsupported, "sudo is not available on Windows; run backscratcher in an elevated session to kill other users' processes")
	}
	if in.Tree {
		if sig != "kill" {
			return nil, failure.Errorf(failure.Unsupported, "signal %q is not supported on Windows (only kill)", sig)
		}
		return proc.KillTree(in.PID)
	}
	if err := proc.Signal(in.PID, sig); err != nil {
		return nil, err
	}
	return []int{in.PID}, nil
}

// ---- svc_list / svc_control ----

// connectSCM opens the Service Control Manager with read/enumerate rights so non-admin users can list and query services
// (mgr.Connect requests all access rights and fails without elevation).
func connectSCM() (*mgr.Mgr, error) {
	h, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT|windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return nil, fmt.Errorf("open service control manager: %w", err)
	}
	return &mgr.Mgr{Handle: h}, nil
}

func openService(m *mgr.Mgr, name string, access uint32) (*mgr.Service, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.OpenService(m.Handle, p, access)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return nil, failure.Errorf(failure.Missing, "service %q not found (use the service name, not the display name; see svc_list)", name)
		}
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return nil, fmt.Errorf("access denied to service %q (changing services needs an elevated session)", name)
		}
		return nil, err
	}
	return &mgr.Service{Name: name, Handle: h}, nil
}

var svcStates = map[svc.State]string{
	svc.Stopped: "stopped", svc.StartPending: "starting", svc.StopPending: "stopping", svc.Running: "running",
	svc.ContinuePending: "starting", svc.PausePending: "stopping", svc.Paused: "paused",
}

func startModeName(c mgr.Config) string {
	switch c.StartType {
	case mgr.StartAutomatic:
		if c.DelayedAutoStart {
			return "delayed-auto"
		}
		return "auto"
	case mgr.StartManual:
		return "manual"
	case mgr.StartDisabled:
		return "disabled"
	case windows.SERVICE_BOOT_START:
		return "boot"
	case windows.SERVICE_SYSTEM_START:
		return "system"
	}
	return strconv.Itoa(int(c.StartType))
}

func listServices(_ context.Context, _ *Deps, user bool) ([]Service, error) {
	if user {
		return nil, failure.Errorf(failure.Unsupported, "user applies to systemd on Linux")
	}
	m, err := connectSCM()
	if err != nil {
		return nil, err
	}
	defer m.Disconnect()
	var needed, count, resume uint32
	var buf []byte
	for {
		var p *byte
		if len(buf) > 0 {
			p = &buf[0]
		}
		err = windows.EnumServicesStatusEx(m.Handle, windows.SC_ENUM_PROCESS_INFO, windows.SERVICE_WIN32,
			windows.SERVICE_STATE_ALL, p, uint32(len(buf)), &needed, &count, &resume, nil)
		if err == nil {
			break
		}
		if !errors.Is(err, windows.ERROR_MORE_DATA) {
			return nil, err
		}
		buf = make([]byte, needed)
		resume = 0
	}
	var out []Service
	if count == 0 {
		return out, nil
	}
	entries := unsafe.Slice((*windows.ENUM_SERVICE_STATUS_PROCESS)(unsafe.Pointer(&buf[0])), count)
	for _, e := range entries {
		s := Service{
			Name:        windows.UTF16PtrToString(e.ServiceName),
			Description: windows.UTF16PtrToString(e.DisplayName),
			State:       svcStates[svc.State(e.ServiceStatusProcess.CurrentState)],
			PID:         int(e.ServiceStatusProcess.ProcessId),
		}
		if sv, err := openService(m, s.Name, windows.SERVICE_QUERY_CONFIG); err == nil {
			if c, err := sv.Config(); err == nil {
				s.StartMode = startModeName(c)
			}
			sv.Close()
		}
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b Service) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
}

// serviceActions are the svc_control actions on Windows.
var serviceActions = []string{"start", "stop", "restart", "enable", "disable", "pause", "continue"}

// errInProgress reports that a service did not reach the state an action asked for in time.
var errInProgress = errors.New("in progress")

// controlService applies the action through the Service Control Manager and waits up to wait for
// the service to reach the state it asks for; after that the result has in_progress (for restart,
// see restartWithin; for a service that stops instead, see serviceStoppedError). The action
// "status" (svc_status) only reads the state, and enable and disable only update the start type;
// they do not use wait.
func controlService(ctx context.Context, _ *Deps, in SvcControlInput, action string, wait time.Duration) (SvcControlOutput, error) {
	var out SvcControlOutput
	if in.User || in.Sudo {
		return out, failure.Errorf(failure.Unsupported, "user and sudo apply to Linux only")
	}
	m, err := connectSCM()
	if err != nil {
		return out, err
	}
	defer m.Disconnect()
	access := uint32(windows.SERVICE_QUERY_STATUS | windows.SERVICE_QUERY_CONFIG)
	switch action {
	case "start":
		access |= windows.SERVICE_START
	case "stop":
		access |= windows.SERVICE_STOP
	case "restart":
		access |= windows.SERVICE_START | windows.SERVICE_STOP
	case "enable", "disable":
		access |= windows.SERVICE_CHANGE_CONFIG
	case "pause", "continue":
		access |= windows.SERVICE_PAUSE_CONTINUE
	}
	s, err := openService(m, in.Name, access)
	if err != nil {
		return out, err
	}
	defer s.Close()
	switch action {
	case "start":
		err = startService(ctx, s, wait)
	case "stop":
		err = stopService(ctx, s, wait)
	case "restart":
		err = restartWithin(wait,
			func(wait time.Duration) error { return stopService(ctx, s, wait) },
			func(wait time.Duration) error { return startService(ctx, s, wait) })
	case "pause":
		if _, err = s.Control(svc.Pause); err == nil {
			err = waitServiceState(ctx, s, svc.Paused, wait)
		}
	case "continue":
		if _, err = s.Control(svc.Continue); err == nil {
			err = waitServiceState(ctx, s, svc.Running, wait)
		}
	case "enable", "disable":
		var c mgr.Config
		if c, err = s.Config(); err == nil {
			if action == "enable" {
				if c.StartType == mgr.StartDisabled || c.StartType == mgr.StartManual {
					c.StartType = mgr.StartAutomatic
				}
			} else {
				c.StartType = mgr.StartDisabled
			}
			err = s.UpdateConfig(c)
		}
	}
	switch {
	case errors.Is(err, errInProgress):
		out.InProgress = true
	case err != nil:
		return out, fmt.Errorf("%s %s: %w", action, in.Name, err)
	}
	st, err := s.Query()
	if err != nil {
		return out, err
	}
	out.Service = &Service{Name: in.Name, State: svcStates[st.State], PID: int(st.ProcessId)}
	out.Properties = map[string]string{"ExitCode": strconv.Itoa(int(st.Win32ExitCode))}
	if st.Win32ExitCode == uint32(windows.ERROR_SERVICE_SPECIFIC_ERROR) {
		out.Properties["ServiceSpecificExitCode"] = strconv.Itoa(int(st.ServiceSpecificExitCode))
	}
	if c, err := s.Config(); err == nil {
		out.Service.Description = c.DisplayName
		out.Service.StartMode = startModeName(c)
		out.Properties["BinaryPath"] = c.BinaryPathName
		out.Properties["Account"] = c.ServiceStartName
		out.Properties["Description"] = c.Description
		if len(c.Dependencies) > 0 {
			out.Properties["Dependencies"] = strings.Join(c.Dependencies, ", ")
		}
	}
	return out, nil
}

// restartWithin stops a service and starts it again, for at most wait in all. When the stop takes
// longer, nothing would start the service later, so that is an error and not errInProgress.
func restartWithin(wait time.Duration, stop, start func(wait time.Duration) error) error {
	deadline := time.Now().Add(wait)
	if err := stop(wait); errors.Is(err, errInProgress) {
		return failure.Uncertain(failure.Timeout).Wrap(fmt.Errorf("the service did not stop within wait_sec (%d s), so it was not started; check with svc_status that it has stopped, then use action start", int(wait.Seconds())))
	} else if err != nil {
		return err
	}
	return start(max(time.Until(deadline), 0))
}

func waitServiceState(ctx context.Context, s *mgr.Service, want svc.State, wait time.Duration) error {
	return pollServiceState(ctx, s.Query, want, wait)
}

// serviceStoppedError reports that a service stopped while an action waited for another state.
type serviceStoppedError struct{ status svc.Status }

func (e *serviceStoppedError) Error() string {
	if e.status.Win32ExitCode == uint32(windows.ERROR_SERVICE_SPECIFIC_ERROR) {
		return fmt.Sprintf("the service stopped with the service-specific exit code %d", e.status.ServiceSpecificExitCode)
	}
	if e.status.Win32ExitCode == 0 {
		return "the service stopped with exit code 0"
	}
	return fmt.Sprintf("the service stopped with exit code %d (%s)", e.status.Win32ExitCode, windows.Errno(e.status.Win32ExitCode))
}

// startResult turns the result of waiting for a started service into that of the start. alreadyRunning
// is set when the Service Control Manager refused the start because the service was running or
// stopping: a stop seen then means that nothing started it. A service that ends by itself without an
// error, as one that only does its work once, is a success with the state stopped.
func startResult(alreadyRunning bool, err error) error {
	var stopped *serviceStoppedError
	switch {
	case !errors.As(err, &stopped):
		return err
	case alreadyRunning:
		return fmt.Errorf("the service was already running or stopping, so it was not started, and then stopped; use action start again: %w", err)
	case stopped.status.Win32ExitCode == 0:
		return nil
	}
	return fmt.Errorf("the service started but did not stay running; see log_query for its messages: %w", err)
}

// pollServiceState waits up to wait until query reports the state want. A service that stops instead
// does not get there any more, so that ends the wait with a serviceStoppedError.
func pollServiceState(ctx context.Context, query func() (svc.Status, error), want svc.State, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		st, err := query()
		if err != nil {
			return err
		}
		if st.State == want {
			return nil
		}
		if st.State == svc.Stopped {
			return &serviceStoppedError{st}
		}
		if !time.Now().Before(deadline) {
			return errInProgress
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func startService(ctx context.Context, s *mgr.Service, wait time.Duration) error {
	err := s.Start()
	alreadyRunning := errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING)
	if err != nil && !alreadyRunning {
		return err
	}
	return startResult(alreadyRunning, waitServiceState(ctx, s, svc.Running, wait))
}

func stopService(ctx context.Context, s *mgr.Service, wait time.Duration) error {
	if _, err := s.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		return err
	}
	return waitServiceState(ctx, s, svc.Stopped, wait)
}

// ---- log_query ----

var eventLevels = map[string]int{"critical": 1, "error": 2, "warning": 3, "information": 4, "info": 4, "verbose": 5}
var eventLevelNames = map[int]string{0: "information", 1: "critical", 2: "error", 3: "warning", 4: "information", 5: "verbose"}

// event is one event of wevtutil's RenderedXml.
type event struct {
	System struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		} `xml:"Provider"`
		EventID  int    `xml:"EventID"`
		Task     string `xml:"Task"`
		Opcode   string `xml:"Opcode"`
		Keywords string `xml:"Keywords"`
		Computer string `xml:"Computer"`
		Security struct {
			UserID string `xml:"UserID,attr"`
		} `xml:"Security"`
		EventRecordID string `xml:"EventRecordID"`
		Level         int    `xml:"Level"`
		TimeCreated   struct {
			SystemTime string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
		Execution struct {
			ProcessID int `xml:"ProcessID,attr"`
		} `xml:"Execution"`
	} `xml:"System"`
	EventData struct {
		Data []struct {
			Name  string `xml:"Name,attr"`
			Value string `xml:",chardata"`
		} `xml:"Data"`
	} `xml:"EventData"`
	RenderingInfo struct {
		Message string `xml:"Message"`
		Level   string `xml:"Level"`
	} `xml:"RenderingInfo"`
}

// CommandArgs passes the wevtutil that log_query starts to the command policy.
func (in LogQueryInput) CommandArgs(string) ([]string, string) {
	argv := []string{"wevtutil"} // An invalid argument fails the call on its own; only the program matters here.
	if query, err := eventQuery(in, in.Cursor); err == nil {
		argv = eventArgs(in, query, cmp.Or(in.MaxEntries, 100))
	}
	return argv[:1], strings.Join(argv, " ")
}

// eventArgs builds the wevtutil command line that reads the newest n events matching query.
func eventArgs(in LogQueryInput, query string, n int) []string {
	return []string{"wevtutil", "qe", cmp.Or(in.Log, "System"), "/q:" + query, "/c:" + strconv.Itoa(n), "/rd:true", "/f:RenderedXml", "/e:Events"}
}

// logPager reads the event log newest first (wevtutil /rd:true), continuing below the oldest event
// read so far by its EventRecordID.
func logPager(d *Deps, in LogQueryInput) (logPage, error) {
	if in.User || in.Sudo {
		return nil, failure.Errorf(failure.Unsupported, "user and sudo apply to Linux only")
	}
	if in.Cursor != "" {
		// The cursor goes into the XPath filter: only an EventRecordID is accepted.
		if _, err := strconv.ParseUint(in.Cursor, 10, 64); err != nil {
			return nil, failure.Errorf(failure.Invalid, "invalid cursor %q: pass the next_cursor of a previous log_query result", in.Cursor)
		}
	}
	if _, err := eventQuery(in, ""); err != nil {
		return nil, err
	}
	fields, err := newFieldSet(in.Fields)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, n int, cursor string) ([]LogEntry, string, error) {
		query, _ := eventQuery(in, cursor)
		// wevtutil output encoding varies (UTF-16, UTF-8, or console code page), so capture raw bytes and auto-detect.
		res, err := proc.Run(ctx, d.procSpec(CommandSpec{Argv: eventArgs(in, query, n)}), proc.Options{
			Groups:    d.groups(),
			Timeout:   d.logTimeout(ctx),
			MaxOutput: 64 << 20,
		})
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		if err != nil {
			return nil, "", err
		}
		res.Stdout, res.Stderr = decodeToolOutput(res.Stdout), decodeToolOutput(res.Stderr)
		if res.ExitCode != 0 {
			return nil, "", fmt.Errorf("wevtutil failed (exit %d): %s", res.ExitCode, strings.TrimSpace(res.Stderr+res.Stdout))
		}
		return parseEvents(res.Stdout, fields)
	}, nil
}

// eventQuery builds the XPath filter for priority, provider, event ID and time range, and for
// events older than the record ID before when it is set.
func eventQuery(in LogQueryInput, before string) (string, error) {
	var conds []string
	if before != "" {
		conds = append(conds, "EventRecordID<"+before)
	}
	if in.Priority != "" {
		lv, ok := eventLevels[strings.ToLower(in.Priority)]
		if !ok {
			return "", failure.Errorf(failure.Invalid, "unknown priority %q (use critical, error, warning, information or verbose)", in.Priority)
		}
		var ors []string
		for l := 1; l <= lv; l++ {
			ors = append(ors, fmt.Sprintf("Level=%d", l))
		}
		if lv >= 4 {
			ors = append(ors, "Level=0")
		}
		conds = append(conds, "("+strings.Join(ors, " or ")+")")
	}
	if in.Unit != "" {
		conds = append(conds, fmt.Sprintf("Provider[@Name='%s']", strings.ReplaceAll(in.Unit, "'", "")))
	}
	if in.EventID != 0 {
		conds = append(conds, fmt.Sprintf("EventID=%d", in.EventID))
	}
	for _, b := range []struct{ op, val string }{{">=", in.Since}, {"<=", in.Until}} {
		if b.val == "" {
			continue
		}
		t, err := parseSince(b.val)
		if err != nil {
			return "", err
		}
		conds = append(conds, fmt.Sprintf("TimeCreated[@SystemTime%s'%s']", b.op, t.UTC().Format("2006-01-02T15:04:05.000Z")))
	}
	if len(conds) == 0 {
		return "*", nil
	}
	return "*[System[" + strings.Join(conds, " and ") + "]]", nil
}

// eventFields picks the structured fields that fs asks for out of one event: Computer, UserID, Task,
// Opcode and Keywords of the System part, and the EventData values by name. An unnamed Data is
// Data1, Data2, ... in the order of the unnamed ones. A field the event does not have is left out.
func eventFields(e *event, fs *fieldSet) map[string]string {
	if fs == nil {
		return nil
	}
	out := map[string]string{}
	set := func(name, value string) {
		if value != "" && (fs.all || fs.named(name)) {
			out[name] = value
		}
	}
	set("Computer", e.System.Computer)
	set("UserID", e.System.Security.UserID)
	set("Task", e.System.Task)
	set("Opcode", e.System.Opcode)
	set("Keywords", e.System.Keywords)
	unnamed := 0
	for _, d := range e.EventData.Data {
		name := d.Name
		if name == "" {
			unnamed++
			name = "Data" + strconv.Itoa(unnamed)
		}
		set(name, d.Value)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseEvents converts wevtutil RenderedXml output (newest first) to log entries and returns the
// record ID of the last (oldest) event.
func parseEvents(out string, fs *fieldSet) ([]LogEntry, string, error) {
	var doc struct {
		Events []event `xml:"Event"`
	}
	// Strip the XML declaration before unmarshaling the UTF-8 body.
	body := out
	if i := strings.Index(body, "?>"); strings.HasPrefix(strings.TrimSpace(body), "<?xml") && i >= 0 {
		body = body[i+2:]
	}
	if err := xml.Unmarshal([]byte(body), &doc); err != nil {
		return nil, "", fmt.Errorf("parse wevtutil output: %w", err)
	}
	entries := make([]LogEntry, 0, len(doc.Events))
	last := ""
	for _, e := range doc.Events {
		msg := strings.TrimSpace(e.RenderingInfo.Message)
		if msg == "" {
			var values []string
			for _, d := range e.EventData.Data {
				values = append(values, d.Value)
			}
			msg = strings.Join(values, "; ")
		}
		entry := LogEntry{
			Priority: eventLevelNames[e.System.Level],
			Source:   e.System.Provider.Name,
			PID:      e.System.Execution.ProcessID,
			EventID:  e.System.EventID,
			Message:  msg,
			Fields:   eventFields(&e, fs),
			cursor:   e.System.EventRecordID,
		}
		if t, err := time.Parse(time.RFC3339Nano, e.System.TimeCreated.SystemTime); err == nil {
			entry.Time = t.Local().Format(time.RFC3339)
		}
		entries, last = append(entries, entry), e.System.EventRecordID
	}
	return entries, last, nil
}

// decodeToolOutput converts Windows command output to UTF-8, trying UTF-16 (BOM or heuristic), UTF-8, then the console code page.
func decodeToolOutput(s string) string {
	b := []byte(s)
	if enc, n, ok := textenc.DetectUnicode(b); ok {
		return enc.Decode(b[n:])
	}
	s, _ = textenc.Console().DecodeUnlessUTF8(b)
	return s
}

// ---- disk_list ----

func listDisks(bool) ([]Disk, error) {
	n, err := windows.GetLogicalDriveStrings(0, nil)
	if err != nil {
		return nil, err
	}
	buf := make([]uint16, n)
	if _, err := windows.GetLogicalDriveStrings(n, &buf[0]); err != nil {
		return nil, err
	}
	var out []Disk
	for _, root := range strings.Split(strings.TrimRight(string(utf16Decode(buf)), "\x00"), "\x00") {
		if root == "" {
			continue
		}
		p, _ := windows.UTF16PtrFromString(root)
		dk := Disk{Mount: root, Type: driveType(windows.GetDriveType(p))}
		var fsName [64]uint16
		if windows.GetVolumeInformation(p, nil, 0, nil, nil, nil, &fsName[0], uint32(len(fsName))) == nil {
			dk.Type += " " + windows.UTF16ToString(fsName[:])
		}
		var avail, total, free uint64
		if windows.GetDiskFreeSpaceEx(p, &avail, &total, &free) == nil {
			dk.TotalBytes, dk.UsedBytes, dk.FreeBytes = total, total-free, avail
		}
		out = append(out, dk)
	}
	return out, nil
}

func utf16Decode(b []uint16) string {
	return string(utf16.Decode(b))
}

func driveType(t uint32) string {
	switch t {
	case windows.DRIVE_REMOVABLE:
		return "removable"
	case windows.DRIVE_FIXED:
		return "fixed"
	case windows.DRIVE_REMOTE:
		return "network"
	case windows.DRIVE_CDROM:
		return "cdrom"
	case windows.DRIVE_RAMDISK:
		return "ramdisk"
	}
	return "unknown"
}
