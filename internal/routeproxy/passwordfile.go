package routeproxy

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf16"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// maxPasswordFileBytes bounds how much of the password file is read; only its first line is used.
const maxPasswordFileBytes = 64 << 10

// readPasswordFile returns the first line of the password file after checking that it is a regular
// file that only the current user can use: no permission for the group or others on Unix, and a
// DACL that allows nobody but the user, SYSTEM, Administrators and the creator owner on Windows (see
// ownerdir.OpenPrivate, also for the accepted owners).
// A UTF-8 or UTF-16LE byte order mark is accepted, as editors and Windows PowerShell 5.1
// redirection write them.
func readPasswordFile(path string) (string, error) {
	f, err := ownerdir.OpenPrivate(path)
	if err != nil {
		if errors.Is(err, ownerdir.ErrBadPermissions) {
			return "", fmt.Errorf("%w; the password file must be readable only by you (chmod 600 on Linux and macOS; on Windows remove access for other users from its ACL)", err)
		}
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxPasswordFileBytes))
	if err != nil {
		return "", fmt.Errorf("cannot read password file %s: %v", path, err)
	}
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		b = b[3:]
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		u := make([]uint16, (len(b)-2)/2)
		for i := range u {
			u[i] = uint16(b[2+2*i]) | uint16(b[3+2*i])<<8
		}
		b = []byte(string(utf16.Decode(u)))
	}
	if len(b) == 0 {
		return "", fmt.Errorf("password file %s is empty", path)
	}
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		b = b[:i]
	}
	return string(bytes.TrimRight(b, "\r")), nil
}
