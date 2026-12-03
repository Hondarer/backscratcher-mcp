package ownerdir

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Restrict replaces the DACL of the directory at path with a protected one that grants full
// access to the current user only; files created inside inherit it. Call it only for a directory
// that was just created: it removes every other access, including that of administrators.
func Restrict(path string) error {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

// created applies the owner-only DACL to a directory that Ensure has just made.
func created(path string) error { return Restrict(path) }

// check verifies that path is a real directory owned by the current user whose DACL allows nobody
// else. Access for SYSTEM, administrators and the creator owner is accepted: they can take any
// access, and a user's own folders carry them by default. It changes nothing.
func check(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf("%s is not a directory (a link or a junction is not accepted)", path)
	}
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("read the permissions of %s: %w", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return fmt.Errorf("read the owner of %s: %v", path, err)
	}
	if !owner.Equals(user.User.Sid) && !isAdministrators(owner) {
		return fmt.Errorf("%s belongs to another user (%s); remove it or choose another directory", path, owner)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("read the permissions of %s: %w", path, err)
	}
	if acl == nil {
		return fmt.Errorf("%s has no access control list, so everyone can use it; remove it or choose another directory", path)
	}
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			return fmt.Errorf("read the permissions of %s: %w", path, err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Mask == 0 {
			continue
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !trusted(sid, user.User.Sid) {
			return fmt.Errorf("%s is accessible to other users (%s is allowed); use a directory that only you can use", path, accountName(sid))
		}
	}
	return nil
}

// isAdministrators reports whether sid is the Administrators group, the owner that an elevated
// process gives the directories it creates.
func isAdministrators(sid *windows.SID) bool {
	known, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	return err == nil && sid.Equals(known)
}

// trusted reports whether access for sid does not make the directory shared: the user, SYSTEM,
// administrators and the creator owner.
func trusted(sid, user *windows.SID) bool {
	if sid.Equals(user) || isAdministrators(sid) {
		return true
	}
	for _, kind := range []windows.WELL_KNOWN_SID_TYPE{windows.WinLocalSystemSid, windows.WinCreatorOwnerSid} {
		if known, err := windows.CreateWellKnownSid(kind); err == nil && sid.Equals(known) {
			return true
		}
	}
	return false
}

// accountName returns DOMAIN\name for sid, or its string form.
func accountName(sid *windows.SID) string {
	if name, domain, _, err := sid.LookupAccount(""); err == nil {
		if domain != "" {
			return domain + `\` + name
		}
		return name
	}
	return sid.String()
}
