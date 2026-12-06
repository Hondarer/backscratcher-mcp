package sshpass

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The password is sent once per ssh process, and that rule rests on a record file. When the record
// cannot be made the password must not be sent, instead of being sent again at every prompt.
func TestFirstUseReportsAFailedRecord(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if first, err := firstUse(notADir, "alice@hop1", 1234); err == nil || first {
		t.Errorf("firstUse in a place that cannot hold the record = %v, %v; want an error and not first", first, err)
	}
	dir := t.TempDir()
	if first, err := firstUse(dir, "alice@hop1", 1234); err != nil || !first {
		t.Errorf("first use = %v, %v", first, err)
	}
	if first, err := firstUse(dir, "alice@hop1", 1234); err != nil || first {
		t.Errorf("second use = %v, %v; want not first without an error", first, err)
	}
}

func TestServeDoesNotSendWhenTheRecordCannotBeMade(t *testing.T) {
	dir := storeDir(t)
	t.Setenv(dirEnv, dir)
	t.Setenv(markerEnv, ModeModern)
	t.Setenv(nextEnv, "")
	if err := Set("alice@hop1", "secret"); err != nil {
		t.Fatal(err)
	}
	// A directory that can be read but not written: the password is found, the record cannot be made.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if f, err := os.Create(filepath.Join(dir, "probe")); err == nil {
		f.Close()
		os.Remove(f.Name())
		t.Skip("the directory is writable despite its mode (running as root, or on Windows)")
	}
	var out, errb bytes.Buffer
	ran, code := Serve([]string{"backscratcher", "alice@hop1's password: "}, &out, &errb)
	if !ran || code == 0 || out.Len() != 0 {
		t.Errorf("Serve = %v %d %q; the password must not be sent", ran, code, out.String())
	}
	if !strings.Contains(errb.String(), "not sent") {
		t.Errorf("stderr = %q, want the reason", errb.String())
	}
}
