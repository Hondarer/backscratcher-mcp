package sessionenv

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if ran, code := Serve(); ran {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestServeRequiresCaptureEnvironmentAndExactArgument(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	dir := t.TempDir()
	t.Setenv(captureEnvName, "")
	os.Args = []string{"test", captureBeforeArg}
	if ran, _ := Serve(); ran {
		t.Fatal("Serve ran without the capture environment")
	}
	t.Setenv(captureEnvName, dir)
	os.Args = []string{"test", captureBeforeArg, "extra"}
	if ran, _ := Serve(); ran {
		t.Fatal("Serve ran with extra arguments")
	}
	os.Args = []string{"test", "--mcp"}
	if ran, _ := Serve(); ran {
		t.Fatal("Serve ran with an unsupported capture argument")
	}
}

func TestServeWritesJSONWithoutStdout(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	capture, err := Prepare()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := capture.Cleanup(); err != nil {
			t.Errorf("cleanup capture: %v", err)
		}
	})
	t.Setenv(captureEnvName, capture.Dir)
	t.Setenv(captureExeEnvName, "helper path")
	beforeValue := "before\n\"quoted\" 日本語"
	afterValue := "after\n\"quoted\" 日本語"
	t.Setenv("BACKSCRATCHER_CAPTURE_TEST", beforeValue)

	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	os.Args = []string{"test", captureBeforeArg}
	ran, code := Serve()
	if !ran || code != 0 {
		writer.Close()
		os.Stdout = oldStdout
		t.Fatalf("before Serve() = (%v, %d)", ran, code)
	}
	t.Setenv("BACKSCRATCHER_CAPTURE_TEST", afterValue)
	os.Args = []string{"test", captureAfterArg}
	ran, code = Serve()
	writer.Close()
	os.Stdout = oldStdout
	out, readErr := io.ReadAll(reader)
	reader.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !ran || code != 0 {
		t.Fatalf("Serve() = (%v, %d)", ran, code)
	}
	if len(out) != 0 {
		t.Fatalf("Serve wrote to stdout: %q", out)
	}
	b, err := os.ReadFile(filepath.Join(capture.Dir, captureBeforeFile))
	if err != nil {
		t.Fatal(err)
	}
	var before captureFile
	if err := json.Unmarshal(b, &before); err != nil {
		t.Fatal(err)
	}
	if before.Version != captureVersion || before.Skipped != 0 {
		t.Fatalf("before capture metadata = %#v", before)
	}
	if before.Env["BACKSCRATCHER_CAPTURE_TEST"] != beforeValue {
		t.Fatalf("before value = %q", before.Env["BACKSCRATCHER_CAPTURE_TEST"])
	}
	if _, ok := before.Env[captureEnvName]; !ok {
		t.Fatal("capture helper did not include its current environment")
	}
	after, err := capture.ReadAfter()
	if err != nil {
		t.Fatal(err)
	}
	if after["BACKSCRATCHER_CAPTURE_TEST"] != afterValue {
		t.Fatalf("after value = %q", after["BACKSCRATCHER_CAPTURE_TEST"])
	}
	for _, file := range []string{captureBeforeFile, captureAfterFile} {
		info, err := os.Stat(filepath.Join(capture.Dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
			t.Errorf("%s mode = %04o, want 0600", file, info.Mode().Perm())
		}
	}
}

func TestServeRejectsExistingFileAndReportsToStderr(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	dir := t.TempDir()
	path := filepath.Join(dir, captureAfterFile)
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(captureEnvName, dir)
	os.Args = []string{"test", captureAfterArg}
	oldStdout, oldStderr := os.Stdout, os.Stderr
	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = stdoutWriter
	os.Stderr = writer
	ran, code := Serve()
	stdoutWriter.Close()
	writer.Close()
	os.Stdout = oldStdout
	os.Stderr = oldStderr
	stdout, stdoutErr := io.ReadAll(stdoutReader)
	stdoutReader.Close()
	diagnostic, readErr := io.ReadAll(reader)
	reader.Close()
	if stdoutErr != nil {
		t.Fatal(stdoutErr)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !ran || code != 1 || !strings.HasPrefix(string(diagnostic), "backscratcher env capture: ") {
		t.Fatalf("Serve() = (%v, %d), stderr %q", ran, code, diagnostic)
	}
	if len(stdout) != 0 {
		t.Fatalf("Serve wrote to stdout on failure: %q", stdout)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "existing" {
		t.Fatalf("existing file changed: %q, %v", got, err)
	}
}

func TestCaptureEnvironmentSkipsInvalidEntriesAndUsesLastDuplicate(t *testing.T) {
	env, skipped := captureEnvironment([]string{
		"DUP=first", "DUP=last", "INVALID_NAME\xff=value", "INVALID_VALUE=bad\xff", "=C:=C:\\Windows", "NO_SEPARATOR",
	})
	if skipped != 2 {
		t.Fatalf("skipped = %d, want 2", skipped)
	}
	if len(env) != 1 || env["DUP"] != "last" {
		t.Fatalf("env = %#v", env)
	}
}

func TestCaptureReadChecksVersionAndSize(t *testing.T) {
	dir := t.TempDir()
	capture := &Capture{Dir: dir}
	if err := os.WriteFile(filepath.Join(capture.Dir, captureBeforeFile), []byte(`{"version":2,"env":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := capture.ReadBefore(); err == nil || !strings.Contains(err.Error(), "unsupported capture version") {
		t.Fatalf("Read() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(capture.Dir, captureAfterFile), bytes.Repeat([]byte("x"), maxCaptureBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := capture.ReadAfter(); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversized Read() error = %v", err)
	}
}

func TestPrepareAndCleanup(t *testing.T) {
	capture, err := Prepare()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := capture.Cleanup(); err != nil {
			t.Errorf("cleanup capture: %v", err)
		}
	})
	if !filepath.IsAbs(capture.Dir) {
		t.Fatalf("capture dir is not absolute: %q", capture.Dir)
	}
	if !strings.HasPrefix(filepath.Base(capture.Dir), "backscratcher-envcapture-") {
		t.Fatalf("capture dir = %q", capture.Dir)
	}
	if capture.ExtraEnv[captureEnvName] != capture.Dir || capture.ExtraEnv[captureExeEnvName] == "" {
		t.Fatalf("extra env = %#v", capture.ExtraEnv)
	}
	if err := capture.Cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(capture.Dir); !os.IsNotExist(err) {
		t.Fatalf("capture directory still exists: %v", err)
	}
}
