package bridge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/sshpass"
)

// Command returns the transport that runs command to start backscratcher on the target. The
// command's standard error goes to this process's standard error.
func Command(command []string) mcp.Transport { return commandTransport(command, false) }

// commandTransport is Command; detached starts the command without a controlling terminal (see
// sshpass.Detach), so that ssh cannot ask for a password there. A reconnect uses it: no one is
// waiting at the terminal then.
func commandTransport(command []string, detached bool) mcp.Transport {
	cmd := proc.Local(context.Background(), command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout = nil, nil // the MCP connection uses pipes (process.Connect)
	// Supply stored SSH login passwords (backscratcher ssh-pass) to ssh through SSH_ASKPASS. COMMAND
	// may be a script that runs ssh, so the ssh in PATH decides the mode then.
	if self, err := os.Executable(); err == nil {
		ssh := "ssh"
		if sshpass.IsSSH(command[0]) {
			ssh = command[0]
		}
		mode := sshpass.Mode(ssh)
		cmd.Env = sshpass.Env(os.Environ(), self, mode)
		if mode == sshpass.ModeLegacy && !detached {
			sshpass.Detach(cmd)
		}
	}
	cmd.Stderr = os.Stderr // forward SSH stderr to the agent's log
	if detached {
		sshpass.Detach(cmd)
	}
	return &process{cmd: cmd}
}

// process is the transport to a target started as a command: newline-delimited JSON over its
// standard input and output, as the SDK's CommandTransport, with the writes to its standard input
// counted by a channel.Meter.
type process struct {
	cmd   *exec.Cmd
	meter channel.Meter
}

// Meter returns the meter of the writes to the command.
func (p *process) Meter() *channel.Meter { return &p.meter }

// start runs the command and returns its output and its counted input.
func (p *process) start() (io.Reader, *processInput, error) {
	stdout, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	stdin, err := p.cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := p.cmd.Start(); err != nil {
		return nil, nil, err
	}
	// The connection is closed by closing the command's input, not its output.
	return stdout, &processInput{Writer: p.meter.Wrap(stdin), stdin: stdin, cmd: p.cmd}, nil
}

// Connect carries plain MCP over the command (a bridge that needs no channel).
func (p *process) Connect(ctx context.Context) (mcp.Connection, error) {
	stdout, in, err := p.start()
	if err != nil {
		return nil, err
	}
	return (&mcp.IOTransport{Reader: io.NopCloser(stdout), Writer: in}).Connect(ctx)
}

// OpenStream implements channel.StreamTransport: the byte stream of the command for the channel.
func (p *process) OpenStream(context.Context) (io.ReadWriteCloser, error) {
	stdout, in, err := p.start()
	if err != nil {
		return nil, err
	}
	return &processStream{r: stdout, w: in}, nil
}

// processStream is the byte stream of a command. Closing it closes the command's input, which ends
// and reaps the command (see processInput.Close).
type processStream struct {
	r io.Reader
	w *processInput
}

func (s *processStream) Read(b []byte) (int, error)  { return s.r.Read(b) }
func (s *processStream) Write(b []byte) (int, error) { return s.w.Write(b) }
func (s *processStream) Close() error                { return s.w.Close() }

// terminateWait is how long closing a command's input waits for it to exit before each further
// step, as in the SDK's CommandTransport.
var terminateWait = 5 * time.Second

// processInput is the standard input of a command. Closing it ends the command as the MCP stdio
// transport asks: close the input, wait for the command to exit, then terminate it, then kill it.
// Close is idempotent from every entry (the MCP writer and the channel stream): later calls return
// the result of the first.
type processInput struct {
	io.Writer
	stdin io.Closer
	cmd   *exec.Cmd

	once sync.Once
	err  error
}

func (p *processInput) Close() error {
	p.once.Do(func() { p.err = p.close() })
	return p.err
}

// close ends the command. It waits for and terminates the command even when closing the input
// fails, so that the command is always reaped.
func (p *processInput) close() error {
	stdinErr := p.stdin.Close()
	exited := make(chan error, 1)
	go func() { exited <- p.cmd.Wait() }()
	err := p.reap(exited)
	if stdinErr != nil {
		return fmt.Errorf("closing stdin: %v", stdinErr)
	}
	return err
}

// reap waits for the command to exit (the result of cmd.Wait arrives on exited), terminating and then
// killing it after terminateWait each.
func (p *processInput) reap(exited <-chan error) error {
	wait := func() (error, bool) {
		select {
		case err := <-exited:
			return err, true
		case <-time.After(terminateWait):
			return nil, false
		}
	}
	if err, ok := wait(); ok {
		return err
	}
	if p.cmd.Process.Signal(syscall.SIGTERM) == nil {
		if err, ok := wait(); ok {
			return err
		}
	}
	if err := p.cmd.Process.Kill(); err != nil {
		return err
	}
	if err, ok := wait(); ok {
		return err
	}
	return errors.New("unresponsive subprocess")
}
