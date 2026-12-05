package proc

import (
	"context"
	"os"
	"os/exec"
)

// Local returns a command that runs on the local machine (the bridge, a session, the ssh-pass
// wrappers): unlike Command, it stays in this process's group and console and keeps this
// process's environment, and it starts with this process's standard input, output and error so
// that the child can use the terminal, for example to ask for a password. Callers that read the
// output, use pipes or detach the child replace those fields before starting it.
//
// Processes started on the target for a tool go through Command or Run instead, which isolate them
// in a process group, filter the environment and bound the output.
func Local(ctx context.Context, name string, arg ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, arg...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}
