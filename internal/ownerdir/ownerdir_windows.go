package ownerdir

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Restrict replaces the DACL of the directory at path with a protected one that grants full
// access to the current user only; files created inside inherit it. Call it only for a directory
// that was just created: it removes every other access, including that of administrators.
func Restrict(path string) error { return restrict(path, "OICI") }

// RestrictFile replaces the DACL of the file at path with a protected one that grants full access
// to the current user only, so the file passes OpenPrivate wherever it is (the DACL of its
// directory is not inherited).
func RestrictFile(path string) error { return restrict(path, "") }

func restrict(path, inherit string) error {
	user, err := CurrentUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;" + inherit + ";FA;;;" + user.String() + ")")
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

// created applies the owner-only DACL to a directory that Ensure has just made.
func created(path string) error { return Restrict(path) }

// CurrentUser returns the SID of the user this process runs as.
func CurrentUser() (*windows.SID, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return nil, err
	}
	defer token.Close()
	tu, err := token.GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("cannot identify the current user: %v", err)
	}
	return tu.User.Sid.Copy()
}

// IsAdministrators reports whether sid is the BUILTIN\Administrators group.
func IsAdministrators(sid *windows.SID) bool {
	return sid.IsWellKnown(windows.WinBuiltinAdministratorsSid)
}

// AccountName returns DOMAIN\name for sid, or the SID string when it cannot be resolved.
func AccountName(sid *windows.SID) string {
	name, domain, _, err := sid.LookupAccount("")
	switch {
	case err != nil:
		return sid.String()
	case domain == "":
		return name
	default:
		return domain + `\` + name
	}
}

// check verifies that path is a real directory owned by the current user (or Administrators) whose
// DACL allows nobody else. Access for SYSTEM, administrators and the creator owner is accepted, as
// in a user's own profile. It changes nothing.
func check(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf("%s is not a directory (a link or a junction is not accepted)", path)
	}
	reason, err := ownerOnly(path)
	if err != nil {
		return err
	}
	if reason != "" {
		return fmt.Errorf("%s %s; use a directory that only you can use", path, reason)
	}
	return nil
}

// OpenPrivate opens the file at path after checking that it is a regular file (not a link) owned
// by the current user (or Administrators) whose DACL allows nobody else, apart from SYSTEM,
// Administrators and the creator owner, any access.
func OpenPrivate(path string) (*os.File, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%w %s: it is not a regular file (a link is not accepted)", ErrBadPermissions, path)
	}
	reason, err := ownerOnly(path)
	if err != nil {
		return nil, err
	}
	if reason != "" {
		return nil, fmt.Errorf("%w %s: it %s", ErrBadPermissions, path, strings.TrimPrefix(reason, "is "))
	}
	return open(path)
}

// ownerOnly returns why path is not for the current user alone ("" when it is): the owner must be
// the user or Administrators, and allow ACEs may name only the user, Administrators, SYSTEM and
// the creator owner.
func ownerOnly(path string) (string, error) {
	user, err := CurrentUser()
	if err != nil {
		return "", err
	}
	owner, dacl, err := security(path)
	if err != nil {
		return "", err
	}
	if !owner.Equals(user) && !IsAdministrators(owner) {
		return fmt.Sprintf("belongs to another user (%s)", AccountName(owner)), nil
	}
	if dacl == nil {
		return "has no access control list, so everyone can use it", nil
	}
	return eachAllowed(path, dacl, func(sid *windows.SID, _ uint32) string {
		if sid.Equals(user) || isWellKnown(sid, windows.WinBuiltinAdministratorsSid, windows.WinLocalSystemSid, windows.WinCreatorOwnerSid) {
			return ""
		}
		return fmt.Sprintf("is accessible to other users (%s is allowed)", AccountName(sid))
	})
}

// trustedInstallerSID is the service SID of NT SERVICE\TrustedInstaller, which OpenSSH accepts
// as an owner and trustee besides the user, Administrators and SYSTEM.
const trustedInstallerSID = "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464"

// writeMask is the set of rights OpenSSH treats as write access (SSH_SECURE_WRITE_MASK in
// contrib/win32/win32compat/w32-sshfileperm.c).
const writeMask = windows.FILE_WRITE_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA |
	windows.FILE_APPEND_DATA | windows.WRITE_DAC | windows.WRITE_OWNER | windows.DELETE

// OpenTrusted applies the check Windows OpenSSH makes of the user's ~/.ssh/config
// (check_secure_file_permission with read_ok set) and opens the file:
//   - the owner is the current user, BUILTIN\Administrators, SYSTEM or TrustedInstaller;
//   - every access-allowed ACE for any other trustee grants no write right. Inherited ACEs count
//     the same; deny ACEs and other ACE types are not examined. A trustee whose SID differs but
//     whose account name, domain and type match the current user (SID history) is the user.
func OpenTrusted(path string) (*os.File, error) {
	user, err := CurrentUser()
	if err != nil {
		return nil, err
	}
	owner, dacl, err := security(path)
	if err != nil {
		return nil, err
	}
	ti, _ := windows.StringToSid(trustedInstallerSID)
	trusted := func(sid *windows.SID) bool {
		return sid.Equals(user) || isWellKnown(sid, windows.WinBuiltinAdministratorsSid, windows.WinLocalSystemSid) ||
			(ti != nil && sid.Equals(ti))
	}
	if !trusted(owner) {
		return nil, fmt.Errorf("%w %s: it is owned by %s; the owner must be you, SYSTEM or Administrators", ErrBadPermissions, path, AccountName(owner))
	}
	if dacl == nil {
		return nil, fmt.Errorf("%w %s: it has no access control list, so everyone may write to it", ErrBadPermissions, path)
	}
	reason, err := eachAllowed(path, dacl, func(sid *windows.SID, mask uint32) string {
		if trusted(sid) || mask&writeMask == 0 || sameAccount(sid, user) {
			return ""
		}
		return fmt.Sprintf("%s has write access; allow writing only to you, SYSTEM and Administrators", AccountName(sid))
	})
	if err != nil {
		return nil, err
	}
	if reason != "" {
		return nil, fmt.Errorf("%w %s: %s", ErrBadPermissions, path, reason)
	}
	return open(path)
}

func open(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s: %v", path, err)
	}
	return f, nil
}

// security returns the owner and the DACL of path; a nil DACL means a null DACL.
func security(path string) (*windows.SID, *windows.ACL, error) {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open %s: %v", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.IsValid() {
		return nil, nil, fmt.Errorf("%w %s: cannot read its owner", ErrBadPermissions, path)
	}
	dacl, _, err := sd.DACL()
	if errors.Is(err, windows.ERROR_OBJECT_NOT_FOUND) {
		return owner, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w %s: cannot read its access control list: %v", ErrBadPermissions, path, err)
	}
	return owner, dacl, nil
}

// eachAllowed calls f for each access-allowed ACE with a non-empty mask and returns the first
// reason f gives.
func eachAllowed(path string, dacl *windows.ACL, f func(sid *windows.SID, mask uint32) string) (string, error) {
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return "", fmt.Errorf("%w %s: cannot read its access control list: %v", ErrBadPermissions, path, err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Mask == 0 {
			continue
		}
		if reason := f((*windows.SID)(unsafe.Pointer(&ace.SidStart)), uint32(ace.Mask)); reason != "" {
			return reason, nil
		}
	}
	return "", nil
}

func isWellKnown(sid *windows.SID, kinds ...windows.WELL_KNOWN_SID_TYPE) bool {
	for _, k := range kinds {
		if sid.IsWellKnown(k) {
			return true
		}
	}
	return false
}

// sameAccount reports whether two SIDs resolve to the same account name, domain and type, as
// OpenSSH checks for SID history entries.
func sameAccount(a, b *windows.SID) bool {
	an, ad, at, err := a.LookupAccount("")
	if err != nil {
		return false
	}
	bn, bd, bt, err := b.LookupAccount("")
	if err != nil {
		return false
	}
	return strings.EqualFold(an, bn) && strings.EqualFold(ad, bd) && at == bt
}
