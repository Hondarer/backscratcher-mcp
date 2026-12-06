package proc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEnvironmentMatchesCommand(t *testing.T) {
	spec := Spec{
		Command: "exit 0",
		Shell:   DefaultShell("cmd"),
		Env:     map[string]string{"PROC_ENVIRONMENT_TEST": "override", "PROC_ENVIRONMENT_ADDED": "added"},
		EnvFilter: func(base []string) []string {
			return append(base, "PROC_ENVIRONMENT_FILTERED=filtered")
		},
	}
	want := Environment(spec)
	cmd, err := Command(context.Background(), spec, spec.Shell)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(cmd.Env)
	slices.Sort(want)
	if !reflect.DeepEqual(cmd.Env, want) {
		t.Fatalf("Command environment differs:\n got: %q\nwant: %q", cmd.Env, want)
	}
	if envLookup(want, "PROC_ENVIRONMENT_FILTERED") != "filtered" || envLookup(want, "PROC_ENVIRONMENT_TEST") != "override" {
		t.Fatalf("Environment() = %q", want)
	}
}

func TestArgvUsesChildPath(t *testing.T) {
	dir := t.TempDir()
	name := "backscratcher-path-probe"
	path := filepath.Join(dir, name)
	if runtime.GOOS == "windows" {
		name += ".hsx"
		path += ".hsx"
		if err := os.WriteFile(path, []byte("probe"), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"PATH": dir}
	if runtime.GOOS == "windows" {
		env["PATHEXT"] = ".HSX"
	}
	cmd, err := Command(context.Background(), Spec{Argv: []string{"backscratcher-path-probe"}, Env: env}, DefaultShell("cmd"))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Err != nil {
		t.Fatalf("Command Err = %v", cmd.Err)
	}
	got, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(cmd.Path, got) {
		t.Fatalf("Command Path = %q, want %q", cmd.Path, got)
	}
}

func TestArgvMissingUsesExistingErrorText(t *testing.T) {
	name := "backscratcher-definitely-missing-proc-program"
	spec := Spec{Argv: []string{name}, Env: map[string]string{"PATH": t.TempDir()}}
	cmd, err := Command(context.Background(), spec, DefaultShell("cmd"))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Err == nil || !errors.Is(cmd.Err, exec.ErrNotFound) {
		t.Fatalf("Command Err = %v", cmd.Err)
	}
	want := fmt.Sprintf("exec: %q: %s", name, exec.ErrNotFound)
	if cmd.Err.Error() != want {
		t.Fatalf("Command Err = %q, want %q", cmd.Err, want)
	}
}

func TestGoExecCommandLookupUsesParentPathAndCanBeReplaced(t *testing.T) {
	parentDir, childDir, emptyDir := t.TempDir(), t.TempDir(), t.TempDir()
	name := "backscratcher-exec-command-path-probe"
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
		t.Setenv("PATHEXT", ".EXE")
		t.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	}
	program := name + ext
	parentPath := filepath.Join(parentDir, program)
	childPath := filepath.Join(childDir, program)
	if runtime.GOOS == "windows" {
		if err := os.WriteFile(parentPath, []byte("parent"), 0600); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(parentPath, []byte("parent"), 0700); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childPath, binary, 0700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(childPath, 0700); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("PATH", parentDir)
	parentCmd := exec.Command(program)
	if parentCmd.Err != nil || !strings.EqualFold(parentCmd.Path, parentPath) {
		t.Fatalf("exec.Command parent lookup: path=%q err=%v, want %q", parentCmd.Path, parentCmd.Err, parentPath)
	}
	parentCmd.Env = []string{"PATH=" + childDir}
	if !strings.EqualFold(parentCmd.Path, parentPath) {
		t.Fatalf("setting cmd.Env changed exec.Command path to %q", parentCmd.Path)
	}
	parentPathAfterEnv := parentCmd.Path

	t.Setenv("PATH", emptyDir)
	cmd := exec.Command(program, "-test.run=^$")
	if cmd.Err == nil || !errors.Is(cmd.Err, exec.ErrNotFound) {
		t.Fatalf("expected parent PATH lookup error, got path=%q err=%v", cmd.Path, cmd.Err)
	}
	parentErr := cmd.Err.Error()
	cmd.Path = childPath
	cmd.Err = nil
	cmd.Env = []string{"PATH=" + childDir}
	if err := cmd.Run(); err != nil {
		t.Fatalf("after replacing cmd.Path and clearing cmd.Err: %v", err)
	}

	procCmd, err := Command(context.Background(), Spec{Argv: []string{program, "-test.run=^$"}, Env: map[string]string{"PATH": childDir}}, DefaultShell("cmd"))
	if err != nil {
		t.Fatal(err)
	}
	if procCmd.Err != nil || !strings.EqualFold(procCmd.Path, childPath) {
		t.Fatalf("proc.Command child lookup: path=%q err=%v, want %q", procCmd.Path, procCmd.Err, childPath)
	}
	if err := procCmd.Run(); err != nil {
		t.Fatalf("proc.Command child executable: %v", err)
	}
	t.Logf("Go %s: exec.Command PATH=%q -> Path=%q Err=nil; setting cmd.Env PATH=%q kept Path=%q",
		runtime.Version(), parentDir, parentPath, childDir, parentPathAfterEnv)
	t.Logf("exec.Command PATH=%q -> Err=%q; set cmd.Path=%q and cmd.Err=nil -> Run succeeded",
		emptyDir, parentErr, childPath)
	t.Logf("proc.Command child PATH=%q -> Path=%q Err=%v; Run succeeded", childDir, procCmd.Path, procCmd.Err)
}

func TestWindowsArgvRelativePathReturnsErrDot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows ErrDot behavior")
	}
	flagName := "NoDefaultCurrentDirectoryInExePath"
	oldValue, hadValue := os.LookupEnv(flagName)
	if err := os.Unsetenv(flagName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if hadValue {
			_ = os.Setenv(flagName, oldValue)
		} else {
			_ = os.Unsetenv(flagName)
		}
	})
	dir, err := os.MkdirTemp(".", "backscratcher-errdot-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Errorf("remove ErrDot probe directory: %v", err)
		}
	})
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	absoluteDir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	relativeDir, err := filepath.Rel(cwd, absoluteDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "backscratcher-errdot-probe.exe"), []byte("probe"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd, err := Command(context.Background(), Spec{
		Argv: []string{"backscratcher-errdot-probe"},
		Env:  map[string]string{"PATH": relativeDir, "PATHEXT": ".EXE"},
	}, DefaultShell("cmd"))
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(cmd.Err, exec.ErrDot) {
		t.Fatalf("relative PATH lookup = Path %q, Err %v; want exec.ErrDot", cmd.Path, cmd.Err)
	}
	t.Logf("relative child PATH lookup -> Path=%q Err=exec.ErrDot", cmd.Path)
}

func TestWindowsOsEnvironSpecialEntries(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows environment block probe")
	}
	var names []string
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "=") {
			continue
		}
		if name, _, ok := strings.Cut(entry[1:], "="); ok {
			names = append(names, "="+name)
		}
	}
	if len(names) == 0 {
		t.Log("os.Environ hidden names: none")
	} else {
		t.Logf("os.Environ hidden names: %q", names)
	}
	result, err := Run(context.Background(), Spec{Command: "ver >nul", Shell: "cmd"}, Options{
		DefaultShell: "cmd",
		Timeout:      30 * time.Second,
		MaxOutput:    1 << 20,
	})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("cmd with os.Environ entries: result=%#v error=%v", result, err)
	}
	t.Log("proc.Command passed the composed environment to cmd successfully")
}

func envLookup(env []string, key string) string {
	for _, entry := range env {
		name, value, ok := strings.Cut(entry, "=")
		if ok && (name == key || (runtime.GOOS == "windows" && strings.EqualFold(name, key))) {
			return value
		}
	}
	return ""
}
