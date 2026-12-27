package proc

import (
	"runtime"
	"slices"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Family is the kind of command language a shell speaks; it decides how a command line is passed
// to the shell and how environment capture is wrapped.
type Family int

const (
	FamilyPOSIX      Family = iota // sh -c
	FamilyCmd                      // cmd /d /s /c
	FamilyPowerShell               // PowerShell loader (powershellArgs)
)

type shell struct {
	name   string
	family Family
}

// The supported shells of each OS, the first being the default where the OS has a fixed one. Adding
// a shell is one row here: the launch arguments, environment capture, validation, error messages
// and the descriptions of tool arguments and flags all come from these tables.
var (
	unixShells    = []shell{{"sh", FamilyPOSIX}, {"bash", FamilyPOSIX}, {"pwsh", FamilyPowerShell}}
	windowsShells = []shell{{"cmd", FamilyCmd}, {"powershell", FamilyPowerShell}, {"pwsh", FamilyPowerShell}}
)

func shellsOf(goos string) []shell {
	if goos == "windows" {
		return windowsShells
	}
	return unixShells
}

func names(table []shell) []string {
	list := make([]string, len(table))
	for i, s := range table {
		list[i] = s.name
	}
	return list
}

// Shells returns the names of the shells supported on this OS.
func Shells() []string { return names(shellsOf(runtime.GOOS)) }

// WindowsShells returns the names of the shells supported on Windows.
func WindowsShells() []string { return names(windowsShells) }

// AllShells returns the names of the shells supported on any OS, each once.
func AllShells() []string {
	var list []string
	for _, s := range append(slices.Clone(unixShells), windowsShells...) {
		if !slices.Contains(list, s.name) {
			list = append(list, s.name)
		}
	}
	return list
}

// JoinShells lists names as "a, b or c".
func JoinShells(list []string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	return strings.Join(list[:len(list)-1], ", ") + " or " + list[len(list)-1]
}

// ShellsDescription describes the supported shells of every OS, for argument and flag descriptions.
func ShellsDescription() string {
	return JoinShells(names(unixShells)) + " on Linux and macOS; " + JoinShells(names(windowsShells)) + " on Windows"
}

// CheckShell returns an error naming the supported shells when name is not a shell of this OS.
func CheckShell(name string) error {
	if _, ok := lookupShell(shellsOf(runtime.GOOS), name); !ok {
		return failure.Errorf(failure.Unsupported, "shell %q is not supported on this OS (use %s)", name, JoinShells(Shells()))
	}
	return nil
}

// CheckWindowsShell returns an error naming the Windows shells when name is not one of them.
func CheckWindowsShell(name string) error {
	if _, ok := lookupShell(windowsShells, name); !ok {
		return failure.Errorf(failure.Invalid, "shell %q is not a Windows shell (use %s)", name, JoinShells(WindowsShells()))
	}
	return nil
}

func lookupShell(table []shell, name string) (shell, bool) {
	i := slices.IndexFunc(table, func(s shell) bool { return s.name == name })
	if i < 0 {
		return shell{}, false
	}
	return table[i], true
}

// familyOf returns the family of a shell supported on any OS.
func familyOf(name string) (Family, bool) {
	if s, ok := lookupShell(unixShells, name); ok {
		return s.family, true
	}
	if s, ok := lookupShell(windowsShells, name); ok {
		return s.family, true
	}
	return 0, false
}
