package ownerdir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// setDACL replaces the DACL of path with the protected one in sddl; %s stands for the current user.
func setDACL(t *testing.T, path, sddl string) {
	t.Helper()
	me, err := CurrentUser()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString(fmt.Sprintf(sddl, me.String()))
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
}

// OpenTrusted (OpenSSH's rule) accepts a file that others can read but not write; OpenPrivate
// accepts only a file that nobody else can use.
func TestOpenTrustedAndOpenPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name             string
		sddl             string
		trusted, private bool
	}{
		{"user only", "D:P(A;;FA;;;%s)", true, true},
		{"user, SYSTEM and Administrators", "D:P(A;;FA;;;%s)(A;;FA;;;SY)(A;;FA;;;BA)", true, true},
		{"Users may read", "D:P(A;;FA;;;%s)(A;;FR;;;BU)", true, false},
		{"Everyone may read", "D:P(A;;FA;;;%s)(A;;FR;;;WD)", true, false},
		{"Users may write", "D:P(A;;FA;;;%s)(A;;FW;;;BU)", false, false},
	} {
		setDACL(t, path, tt.sddl)
		for name, open := range map[string]func(string) (*os.File, error){"OpenTrusted": OpenTrusted, "OpenPrivate": OpenPrivate} {
			want := tt.trusted
			if name == "OpenPrivate" {
				want = tt.private
			}
			f, err := open(path)
			if err == nil {
				f.Close()
			}
			if (err == nil) != want || (err != nil && !errors.Is(err, ErrBadPermissions)) {
				t.Errorf("%s, %s = %v, want accepted %v", tt.name, name, err, want)
			}
		}
	}
	setDACL(t, path, "D:P(A;;FA;;;%s)")
}
