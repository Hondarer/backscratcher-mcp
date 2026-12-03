package ownerdir

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// sddl returns the DACL of path in SDDL form, so that a test can tell whether it changed.
func sddl(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}

func icacls(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("icacls", args...).CombinedOutput(); err != nil {
		t.Fatalf("icacls %v: %v\n%s", args, err, out)
	}
}

// Only a directory that Ensure creates gets the owner-only DACL.
func TestEnsureRestrictsOnlyWhatItCreates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	if err := Ensure(dir); err != nil {
		t.Fatal(err)
	}
	created := sddl(t, dir)
	if !strings.HasPrefix(created, "D:P") || !strings.Contains(created, "(A;OICI;FA;;;") || strings.Count(created, "(A;") != 1 {
		t.Errorf("a new directory should allow only the user, protected: %s", created)
	}
	if err := Ensure(dir); err != nil {
		t.Fatalf("second Ensure: %v", err)
	}
	if got := sddl(t, dir); got != created {
		t.Errorf("Ensure changed an existing directory:\nbefore %s\nafter  %s", created, got)
	}
}

// existingDir returns a directory made by someone else than Ensure, with the access that a user's own
// folder normally carries: the user, SYSTEM and administrators.
func existingDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := Restrict(dir); err != nil {
		t.Fatal(err)
	}
	icacls(t, dir, "/grant", "*S-1-5-18:(OI)(CI)(F)", "*S-1-5-32-544:(OI)(CI)(F)")
	return dir
}

// An existing directory is accepted or refused as it is. Its permissions are not rewritten, so the
// access of SYSTEM and administrators that a folder normally carries is kept.
func TestEnsureKeepsAnExistingDirectory(t *testing.T) {
	dir := existingDir(t)
	before := sddl(t, dir)
	if err := Ensure(dir); err != nil {
		t.Fatalf("a directory that only the user, SYSTEM and administrators can use was refused: %v", err)
	}
	if after := sddl(t, dir); after != before {
		t.Errorf("Ensure changed the DACL:\nbefore %s\nafter  %s", before, after)
	}
	if err := Verify(dir); err != nil {
		t.Errorf("Verify: %v", err)
	}
}
func TestEnsureRefusesASharedDirectory(t *testing.T) {
	for _, tc := range []struct{ name, grant string }{
		{"Everyone", "*S-1-1-0:(OI)(CI)(R)"},
		{"Users", "*S-1-5-32-545:(OI)(CI)(R)"},
		{"Authenticated Users", "*S-1-5-11:(OI)(CI)(R)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := existingDir(t)
			icacls(t, dir, "/grant", tc.grant)
			before := sddl(t, dir)
			err := Ensure(dir)
			if err == nil || !strings.Contains(err.Error(), "accessible to other users") {
				t.Fatalf("err = %v, want a refusal naming that others can access it", err)
			}
			if after := sddl(t, dir); after != before {
				t.Errorf("a refused directory was changed:\nbefore %s\nafter  %s", before, after)
			}
			if Verify(dir) == nil {
				t.Error("Verify accepted a shared directory")
			}
		})
	}
}

func TestEnsureRefusesAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("Ensure of a file: %v", err)
	}
}
