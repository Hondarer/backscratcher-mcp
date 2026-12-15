package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func schedDeps() *Deps { return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()} }

func TestSchedListArgs(t *testing.T) {
	d := schedDeps()
	ctx := context.Background()
	if _, _, err := d.schedList(ctx, nil, SchedListInput{Source: "bogus"}); err == nil || !strings.Contains(err.Error(), "unknown source") {
		t.Errorf("unknown source: %v", err)
	}
	for _, src := range []string{"cron", "systemd", "windows"} {
		_, _, err := d.schedList(ctx, nil, SchedListInput{Source: src})
		unavailable := (src == "windows") != (runtime.GOOS == "windows")
		if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
			if err == nil || !strings.Contains(err.Error(), "not on "+runtime.GOOS) {
				t.Errorf("%s on %s: %v", src, runtime.GOOS, err)
			}
			continue
		}
		if unavailable && (err == nil || !strings.Contains(err.Error(), "not available")) {
			t.Errorf("%s on %s: %v", src, runtime.GOOS, err)
		}
	}
	if runtime.GOOS == "darwin" {
		t.Skip("sched_list is not supported on macOS: only the error was checked")
	}
}

func writeCronFile(t *testing.T, root, path, content string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadCronTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("cron is Linux only and Windows files have no execute bit")
	}
	root := t.TempDir()
	writeCronFile(t, root, "etc/crontab", "# comment\nSHELL=/bin/sh\nPATH=/usr/bin\n\n17 * * * * root  cd / && run-parts   /etc/cron.hourly\n@reboot root /usr/local/bin/boot.sh\n1 2 3 4\n", 0o644)
	writeCronFile(t, root, "etc/cron.d/backup", "MAILTO=x\n*/5 * * * * www-data /opt/b.sh --x=1\n", 0o644)
	writeCronFile(t, root, "var/spool/cron/crontabs/alice", "0 3 * * 1 echo hi > /tmp/o\n", 0o600)
	writeCronFile(t, root, "etc/cron.daily/logrotate", "#!/bin/sh\n", 0o755)
	writeCronFile(t, root, "etc/cron.daily/notexec", "#!/bin/sh\n", 0o644)
	bad := writeCronFile(t, root, "etc/cron.d/secret", "* * * * * root x\n", 0o644)
	unreadable := false
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		if os.Chmod(bad, 0) == nil {
			unreadable = true
		}
	}

	jobs, warnings := schedDeps().readCron(root)
	byKey := map[string]SchedJob{}
	for _, j := range jobs {
		byKey[j.Name+"|"+j.Schedule] = j
	}
	if j := byKey["crontab|17 * * * *"]; j.User != "root" || j.Command != "cd / && run-parts   /etc/cron.hourly" || j.File != "/etc/crontab" || j.Source != "cron" {
		t.Errorf("crontab job: %+v", j)
	}
	if j := byKey["crontab|@reboot"]; j.Command != "/usr/local/bin/boot.sh" || j.User != "root" {
		t.Errorf("@reboot: %+v", j)
	}
	if j := byKey["backup|*/5 * * * *"]; j.User != "www-data" || j.Command != "/opt/b.sh --x=1" || j.File != "/etc/cron.d/backup" {
		t.Errorf("cron.d: %+v", j)
	}
	if j := byKey["alice|0 3 * * 1"]; j.User != "alice" || j.Command != "echo hi > /tmp/o" {
		t.Errorf("user crontab: %+v", j)
	}
	if j := byKey["logrotate|@daily"]; j.Command != "/etc/cron.daily/logrotate" {
		t.Errorf("cron.daily: %+v", j)
	}
	if _, ok := byKey["notexec|@daily"]; ok {
		t.Error("a file that is not executable was listed")
	}
	if len(jobs) != 5+btoi(!unreadable) {
		t.Errorf("%d jobs: %+v", len(jobs), jobs)
	}
	if unreadable {
		if len(warnings) != 1 || !strings.Contains(warnings[0], "/etc/cron.d/secret") {
			t.Errorf("warnings = %q", warnings)
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestReadCronPolicy(t *testing.T) {
	root := t.TempDir()
	writeCronFile(t, root, "etc/crontab", "* * * * * root x\n", 0o644)
	pol, err := policy.New(policy.Options{AllowPaths: []string{t.TempDir()}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: pol}
	jobs, warnings := d.readCron(root)
	if len(jobs) != 0 || len(warnings) != 1 {
		t.Errorf("jobs=%+v warnings=%q", jobs, warnings)
	}
}

func TestParseTimersJSON(t *testing.T) {
	got, err := parseTimersJSON(`[{"next":1797343200000000,"left":1,"last":null,"passed":0,"unit":"a.timer","activates":"a.service"},{"next":null,"last":1797339600000000,"unit":"b.timer","activates":"b.service"}]`)
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if want := time.UnixMicro(1797343200000000).Format(time.RFC3339); got[0].next != want || got[0].last != "" || got[1].next != "" || got[1].activate != "b.service" {
		t.Errorf("%+v", got)
	}
	if _, err := parseTimersJSON("not json"); err == nil {
		t.Error("invalid JSON: no error")
	}
}

func TestParseTimersTable(t *testing.T) {
	row := func(a, b, c, d, e, f string) string {
		return fmt.Sprintf("%-28s%-14s%-28s%-13s%-29s%s\n", a, b, c, d, e, f)
	}
	table := row("NEXT", "LEFT", "LAST", "PASSED", "UNIT", "ACTIVATES") +
		row("Tue 2026-12-15 23:00:00 UTC", "41min left", "Tue 2026-12-15 22:00:01 UTC", "18min ago", "logrotate.timer", "logrotate.service") +
		row("n/a", "n/a", "n/a", "n/a", "snap.timer", "snap.service") +
		"\n2 timers listed.\nPass --all to see loaded but inactive timers, too.\n"
	got := parseTimersTable(table)
	if len(got) != 2 || got[0].unit != "logrotate.timer" || got[0].activate != "logrotate.service" || got[1].next != "" || got[1].last != "" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got[0].next, "2026-12-15") || !strings.Contains(got[0].last, "22:00:01") {
		t.Errorf("times: %+v", got[0])
	}
}

func TestParseShowAndResult(t *testing.T) {
	timers := parseShowBlocks("Id=a.timer\nTimersCalendar={ OnCalendar=*-*-* 03:00:00 ; next_elapse=Wed 2026-12-16 03:00:00 UTC }\nTimersMonotonic={ OnBootSec=15min ; next_elapse=n/a }\n\nId=b.timer\nTimersCalendar=\n")
	if got := timerSchedule(timers["a.timer"]); got != "OnCalendar=*-*-* 03:00:00, OnBootSec=15min" {
		t.Errorf("schedule = %q", got)
	}
	if got := timerSchedule(timers["b.timer"]); got != "" {
		t.Errorf("empty schedule = %q", got)
	}
	svc := parseShowBlocks("Id=a.service\nResult=exit-code\nExecMainStatus=3\nExecStart={ path=/usr/bin/a ; argv[]=/usr/bin/a --opt x ; ignore_errors=no }\n")
	if res, cmd := serviceResult(svc["a.service"]); res != "exit-code (exit status 3)" || cmd != "/usr/bin/a --opt x" {
		t.Errorf("result=%q command=%q", res, cmd)
	}
	if res, _ := serviceResult(map[string]string{"Result": "success", "ExecMainStatus": "0"}); res != "success" {
		t.Errorf("success = %q", res)
	}
}

func TestParseSchtasks(t *testing.T) {
	cols := func(vals map[int]string) string {
		row := make([]string, schtasksColumns+2)
		for i := range row {
			row[i] = `"N/A"`
		}
		for i, v := range vals {
			row[i] = `"` + v + `"`
		}
		return strings.Join(row, ",") + "\r\n"
	}
	header := cols(map[int]string{schtasksName: "TaskName", schtasksNextRun: "Next Run Time"})
	data := header +
		cols(map[int]string{0: "HOST", schtasksName: `\Backup\Nightly`, schtasksNextRun: "2026/12/16 3:00:00", schtasksLastRun: "2026/12/15 3:00:00", schtasksResult: "267011",
			schtasksCommand: `C:\b.exe /x`, schtasksState: "Enabled", schtasksRunAs: "SYSTEM", schtasksSchedule: "Daily at 3:00"}) +
		cols(map[int]string{0: "HOST", schtasksName: "", schtasksCommand: `C:\second.exe`, schtasksSchedule: "At logon"}) +
		header +
		cols(map[int]string{0: "HOST", schtasksName: `\Old`, schtasksState: "Disabled", schtasksResult: "0", schtasksCommand: "COM handler"})
	jobs, err := parseSchtasks(data)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%+v %v", jobs, err)
	}
	j := jobs[0]
	if j.Name != `\Backup\Nightly` || j.LastResult != "0x41303" || j.User != "SYSTEM" || j.Enabled == nil || !*j.Enabled || len(j.Actions) != 2 || j.Schedule != "Daily at 3:00; At logon" || j.NextRun == "" || j.Source != "windows" {
		t.Errorf("job: %+v", j)
	}
	if jobs[1].Enabled == nil || *jobs[1].Enabled || jobs[1].LastResult != "0x0" || jobs[1].NextRun != "" {
		t.Errorf("second: %+v", jobs[1])
	}
}

func TestSchedLive(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("sched_list supports Linux and Windows only")
	}
	src := "systemd"
	if runtime.GOOS == "windows" {
		src = "windows"
	}
	_, out, err := schedDeps().schedList(context.Background(), nil, SchedListInput{Source: src})
	if err != nil {
		t.Skipf("%s is not usable here: %v", src, err)
	}
	if len(out.Jobs) == 0 {
		t.Skipf("no %s jobs on this host", src)
	}
	for _, j := range out.Jobs {
		if j.Source != src || j.Name == "" {
			t.Errorf("job: %+v", j)
		}
	}
	if runtime.GOOS == "linux" {
		if _, all, err := schedDeps().schedList(context.Background(), nil, SchedListInput{}); err != nil || len(all.Jobs) < len(out.Jobs) {
			t.Errorf("all: %v %d", err, len(all.Jobs))
		}
	}
}
