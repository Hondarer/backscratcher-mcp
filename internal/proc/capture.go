package proc

import "fmt"

// WrapCapture runs a before capture, the setup command, and an after capture in the same shell.
// cmd's && associativity makes the after capture depend on the whole setup line's exit status, and
// its capture path is expanded before a batch file runs. PowerShell 5.1 has no &&, so $? and
// $LASTEXITCODE preserve the setup result; sh must save $? before an if statement changes it.
func WrapCapture(shell, line string) (string, error) {
	switch shell {
	case "cmd":
		return `"%HOST_SHELL_ENV_CAPTURE_EXE%" __capture-env-before && ` + line +
			` && "%HOST_SHELL_ENV_CAPTURE_EXE%" __capture-env`, nil
	case "powershell", "pwsh":
		return "& $env:HOST_SHELL_ENV_CAPTURE_EXE __capture-env-before; if (-not $?) { exit 1 }\n" +
			line + "\n" + "$hostShellInitOk = $?; $hostShellInitCode = $LASTEXITCODE\n" +
			"if (-not $hostShellInitOk) { if ($hostShellInitCode) { exit $hostShellInitCode }; exit 1 }\n" +
			"& $env:HOST_SHELL_ENV_CAPTURE_EXE __capture-env", nil
	case "sh", "bash":
		return `"$HOST_SHELL_ENV_CAPTURE_EXE" __capture-env-before || exit 1` + "\n" + line + "\n" +
			`hs_status=$?; if [ "$hs_status" -ne 0 ]; then exit "$hs_status"; fi; "$HOST_SHELL_ENV_CAPTURE_EXE" __capture-env`, nil
	default:
		return "", fmt.Errorf("shell %q is not supported for environment capture", shell)
	}
}
