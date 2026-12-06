package sshpass

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// A stored password file that other users may write to (or read) is refused, not used.
func TestStoreRefusesASharedFile(t *testing.T) {
	t.Setenv(dirEnv, storeDir(t))
	if err := Set("alice@hop1", "s3cret"); err != nil {
		t.Fatal(err)
	}
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	me, err := ownerdir.CurrentUser()
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []string{"(A;;FW;;;BU)", "(A;;FR;;;BU)"} {
		sd, err := windows.SecurityDescriptorFromString(fmt.Sprintf("D:P(A;;FA;;;%s)%s", me, other))
		if err != nil {
			t.Fatal(err)
		}
		acl, _, err := sd.DACL()
		if err != nil {
			t.Fatal(err)
		}
		if err := windows.SetNamedSecurityInfo(filepath.Join(dir, fileName("alice@hop1")), windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Get("alice@hop1"); !errors.Is(err, ownerdir.ErrBadPermissions) {
			t.Errorf("Get with %s = %v, want a refusal", other, err)
		}
	}
	if err := Set("alice@hop1", "s3cret"); err != nil {
		t.Fatal(err)
	}
	if pw, found, err := Get("alice@hop1"); err != nil || !found || pw != "s3cret" {
		t.Errorf("after Set again, Get = %q %v %v", pw, found, err)
	}
}
