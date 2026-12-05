package proc

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Every check rejects a shell that is not in the table with the same message, naming the table's shells.
func TestCheckShellUsesTheTable(t *testing.T) {
	for _, name := range Shells() {
		if err := CheckShell(name); err != nil {
			t.Errorf("CheckShell(%q) = %v", name, err)
		}
	}
	err := CheckShell("fish")
	if err == nil || !strings.Contains(err.Error(), "use "+JoinShells(Shells())) {
		t.Fatalf("CheckShell(fish) = %v", err)
	}
	if _, cmdErr := shellCommand(t.Context(), "fish", "true", false); cmdErr == nil || cmdErr.Error() != err.Error() {
		t.Errorf("shellCommand(fish) = %v, want %v", cmdErr, err)
	}
	for _, name := range WindowsShells() {
		if err := CheckWindowsShell(name); err != nil {
			t.Errorf("CheckWindowsShell(%q) = %v", name, err)
		}
	}
	if err := CheckWindowsShell("bash"); err == nil {
		t.Error("CheckWindowsShell(bash) accepted a shell that Windows does not have")
	}
}

// The descriptions and the families come from the tables of both OSes.
func TestShellTableDerivations(t *testing.T) {
	desc := ShellsDescription()
	for _, name := range AllShells() {
		if !strings.Contains(desc, name) {
			t.Errorf("ShellsDescription() = %q lacks %s", desc, name)
		}
		if _, err := WrapCapture(name, "true"); err != nil {
			t.Errorf("WrapCapture(%q): %v", name, err)
		}
	}
	if _, err := WrapCapture("fish", "true"); err == nil {
		t.Error("WrapCapture(fish) succeeded")
	}
	if !IsPowerShell(Spec{Command: "x"}, "pwsh") || IsPowerShell(Spec{Command: "x"}, "bash") ||
		!IsPowerShell(Spec{Argv: []string{`C:\Windows\System32\WindowsPowerShell\v1.0\PowerShell.exe`}}, "") {
		t.Error("IsPowerShell does not follow the table")
	}
	want := "sh"
	if runtime.GOOS == "windows" {
		want = "cmd"
	}
	if got := DefaultShell("cmd"); got != want {
		t.Errorf("DefaultShell = %q, want %q", got, want)
	}
	if !slices.Equal(AllShells(), []string{"sh", "bash", "pwsh", "cmd", "powershell"}) {
		t.Errorf("AllShells() = %v", AllShells())
	}
}
