package proc

import (
	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// WrapCapture runs a before capture, the setup command, and an after capture in the same shell.
// cmd's && associativity makes the after capture depend on the whole setup line's exit status, and
// its capture path is expanded before a batch file runs. PowerShell 5.1 has no &&, so $? and
// $LASTEXITCODE preserve the setup result; sh must save $? before an if statement changes it.
func WrapCapture(shell, line string) (string, error) {
	family, ok := familyOf(shell)
	if !ok {
		return "", failure.Errorf(failure.Invalid, "shell %q is not supported for environment capture", shell)
	}
	switch family {
	case FamilyCmd:
		return `"%BACKSCRATCHER_ENV_CAPTURE_EXE%" __capture-env-before && ` + line +
			` && "%BACKSCRATCHER_ENV_CAPTURE_EXE%" __capture-env`, nil
	case FamilyPowerShell:
		return "& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env-before; if (-not $?) { exit 1 }\n" +
			line + "\n" + "$backscratcherInitOk = $?; $backscratcherInitCode = $LASTEXITCODE\n" +
			"if (-not $backscratcherInitOk) { if ($backscratcherInitCode) { exit $backscratcherInitCode }; exit 1 }\n" +
			"& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env", nil
	default:
		return `"$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env-before || exit 1` + "\n" + line + "\n" +
			`__backscratcher_status=$?; if [ "$__backscratcher_status" -ne 0 ]; then exit "$__backscratcher_status"; fi; "$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env`, nil
	}
}
