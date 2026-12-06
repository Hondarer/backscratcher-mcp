package ownerdir

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The tests in this file change a process-wide privilege, so they do not use t.Parallel.

// enableRestorePrivilege enables SeRestorePrivilege, which lets the process set the owner of a file
// to another account, and restores the previous state when the test ends.
func enableRestorePrivilege(t *testing.T) {
	t.Helper()
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr("SeRestorePrivilege"), &luid); err != nil {
		token.Close()
		t.Fatal(err)
	}
	set := windows.Tokenprivileges{PrivilegeCount: 1}
	set.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED}
	var prev windows.Tokenprivileges
	var n uint32
	err := windows.AdjustTokenPrivileges(token, false, &set, uint32(unsafe.Sizeof(prev)), &prev, &n)
	// Without the privilege in the token the call still succeeds (ERROR_NOT_ALL_ASSIGNED is not
	// reported here); setOwner then fails and skips the test.
	if err != nil {
		token.Close()
		t.Skip("needs SeRestorePrivilege (an elevated administrator)")
	}
	t.Cleanup(func() {
		if prev.PrivilegeCount > 0 {
			_ = windows.AdjustTokenPrivileges(token, false, &prev, 0, nil, nil)
		}
		token.Close()
	})
}

// setOwner makes sid the owner of path and gives the ownership back to the current user when the test
// ends, before t.TempDir removes the path.
func setOwner(t *testing.T, path string, sid *windows.SID) {
	t.Helper()
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION, sid, nil, nil, nil); err != nil {
		if errors.Is(err, windows.ERROR_INVALID_OWNER) || errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
			t.Skipf("cannot set the owner of %s: %v", path, err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() {
		user, err := CurrentUser()
		if err == nil {
			err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION, user, nil, nil, nil)
		}
		if err != nil {
			t.Errorf("give the ownership of %s back: %v", path, err)
		}
	})
}

// securityString returns the owner and the DACL of path in SDDL form.
func securityString(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}

func wellKnownSID(t *testing.T, s string) *windows.SID {
	t.Helper()
	sid, err := windows.StringToSid(s)
	if err != nil {
		t.Fatal(err)
	}
	return sid
}

// localService is NT AUTHORITY\LOCAL SERVICE, an account that every Windows has.
const localService = "S-1-5-19"

// A folder that another account owns is refused, even when its DACL allows only the user, and it is
// left as it is.
func TestEnsureRefusesADirectoryOfAnotherOwner(t *testing.T) {
	dir := existingDir(t)
	enableRestorePrivilege(t)
	setOwner(t, dir, wellKnownSID(t, localService))
	before := securityString(t, dir)
	err := Ensure(dir)
	if err == nil || !strings.Contains(err.Error(), "belongs to another user") || !strings.Contains(err.Error(), "LOCAL SERVICE") {
		t.Fatalf("Ensure = %v, want a refusal naming LOCAL SERVICE", err)
	}
	if after := securityString(t, dir); after != before {
		t.Errorf("Ensure changed the folder:\nbefore %s\nafter  %s", before, after)
	}
	if err := Verify(dir); err == nil || !strings.Contains(err.Error(), "belongs to another user") {
		t.Errorf("Verify = %v, want the same refusal", err)
	}
}

// Administrators as the owner is accepted: files that an elevated administrator creates get it.
func TestEnsureAcceptsAdministratorsAsOwner(t *testing.T) {
	dir := existingDir(t)
	enableRestorePrivilege(t)
	setOwner(t, dir, wellKnownSID(t, "S-1-5-32-544"))
	if err := Ensure(dir); err != nil {
		t.Fatalf("a folder owned by Administrators was refused: %v", err)
	}
}

// A file that another account owns is refused by both rules: OpenPrivate (the user alone) and
// OpenTrusted (OpenSSH's rule for ~/.ssh/config).
func TestOpenRefusesAFileOfAnotherOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RestrictFile(path); err != nil {
		t.Fatal(err)
	}
	enableRestorePrivilege(t)
	setOwner(t, path, wellKnownSID(t, localService))
	for _, tc := range []struct {
		name string
		open func(string) (*os.File, error)
		want string
	}{
		{"OpenPrivate", OpenPrivate, "belongs to another user"},
		{"OpenTrusted", OpenTrusted, "is owned by"},
	} {
		f, err := tc.open(path)
		if err == nil {
			f.Close()
			t.Errorf("%s accepted a file owned by LOCAL SERVICE", tc.name)
			continue
		}
		if !errors.Is(err, ErrBadPermissions) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s = %v, want ErrBadPermissions with %q", tc.name, err, tc.want)
		}
	}
}
