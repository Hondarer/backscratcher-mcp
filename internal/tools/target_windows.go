//go:build windows

package tools

import (
	"errors"
	"io/fs"
	"os"

	"golang.org/x/sys/windows"
)

// readIdentity opens path without following a reparse point and reads the
// volume serial and file index os.SameFile uses.
func readIdentity(path string) (fileID, error) {
	h, err := openMeta(path)
	if err != nil {
		return fileID{}, err
	}
	defer windows.CloseHandle(h)
	return idFromHandle(h)
}

func idFromHandle(h windows.Handle) (fileID, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return fileID{}, err
	}
	return fileID{vol: info.VolumeSerialNumber, idxHi: info.FileIndexHigh, idxLo: info.FileIndexLow}, nil
}

// openMeta opens path for querying identity only. FILE_FLAG_OPEN_REPARSE_POINT
// keeps a symbolic link or junction as itself; BACKUP_SEMANTICS allows directories.
func openMeta(path string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(p, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return h, nil
}

// identityOpen is the descriptor form of readIdentity: the handle is the object
// named by path, not the target of a reparse point.
func identityOpen(path string) (fileID, error) {
	h, err := openMeta(path)
	if err != nil {
		return fileID{}, err
	}
	defer windows.CloseHandle(h)
	return idFromHandle(h)
}

// openNoFollow opens path for writing and does not follow a final reparse point.
// O_TRUNC is ignored; the caller truncates after comparing the handle's identity.
func openNoFollow(path string, flag int, perm fs.FileMode) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	access := uint32(windows.GENERIC_READ)
	switch flag & (os.O_RDONLY | os.O_WRONLY | os.O_RDWR) {
	case os.O_WRONLY:
		access = windows.GENERIC_WRITE
	case os.O_RDWR:
		access = windows.GENERIC_READ | windows.GENERIC_WRITE
	}
	if flag&os.O_CREATE != 0 {
		access |= windows.GENERIC_WRITE
	}
	if flag&os.O_APPEND != 0 {
		// FILE_APPEND_DATA appends at the kernel. GENERIC_WRITE would write at
		// the current offset instead, and os.File from NewFile does not track
		// append mode itself.
		if flag&os.O_TRUNC == 0 {
			access &^= windows.GENERIC_WRITE
		}
		access |= windows.FILE_APPEND_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA |
			windows.STANDARD_RIGHTS_WRITE | windows.SYNCHRONIZE
	}
	createmode := uint32(windows.OPEN_EXISTING)
	switch {
	case flag&(os.O_CREATE|os.O_EXCL) == (os.O_CREATE | os.O_EXCL):
		createmode = windows.CREATE_NEW
	case flag&os.O_CREATE != 0:
		createmode = windows.OPEN_ALWAYS
	}
	attrs := uint32(windows.FILE_ATTRIBUTE_NORMAL | windows.FILE_FLAG_OPEN_REPARSE_POINT)
	if perm.Perm()&0o200 == 0 && flag&os.O_CREATE != 0 {
		attrs = windows.FILE_ATTRIBUTE_READONLY | windows.FILE_FLAG_OPEN_REPARSE_POINT
	}
	h, err := windows.CreateFile(p, access,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, createmode, attrs, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

func idFromFile(f *os.File) (fileID, error) {
	return idFromHandle(windows.Handle(f.Fd()))
}

// Windows reports a reparse point by opening it (OPEN_REPARSE_POINT), not by
// ELOOP. The caller compares the handle's identity with the recorded file.
func openFollowBlocked(err error) bool {
	return errors.Is(err, windows.ERROR_CANT_ACCESS_FILE)
}
