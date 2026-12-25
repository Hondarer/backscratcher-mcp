package session

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/term"
)

// approveTimeout is how long a detached session holds a question for backscratcher session
// approve before it declines the call.
const approveTimeout = 5 * time.Minute

const approveUsage = `usage: backscratcher session approve [--session NAME]

Answer the confirmation questions of a session started with --detach. The session holds the
call of a tool that the target requires confirmation for (--confirm) until this command answers
it (y or yes accepts, anything else declines), for up to 5 minutes; without an answer in that
time, or when the call is cancelled, the call is declined. Questions that arrive while this
command is not running are shown when it connects.

Run it in a terminal. It needs a terminal on standard input and standard output and exits with
status 2 otherwise: the answer must come from the user, never from the agent's own commands. The
check keeps an agent's backscratcher call from approving by mistake; it does not stop a program
that fakes a terminal. Only one approve runs per session (a second one, or running it against
a foreground session, exits with status 1). Stop it with Ctrl+C or SIGTERM (exit status 0).

Exit status: 0 stopped with Ctrl+C or SIGTERM, 1 failure (including another approve already
running or a foreground session), 2 wrong usage or no terminal, 4 no such session or the
connection to it was lost.
`

// Answers never come from the clients of backscratcher call (see bridge.Local): a session
// takes an answer only on the connection of a control request "approve", which backscratcher
// session approve opens after it has checked that it runs in a terminal. A program that
// connects to the socket itself can send the request too; the terminal check guards against a
// mistake, not against such a program.
//
// Wire format of the approve connection, one JSON object per line:
//
//	session -> approve: {"approve":"ready"} once, then {"id":N,"message":"..."} for a question
//	                    and {"withdraw":N} when the call ended before it was answered;
//	                    or {"error":"..."} instead of ready, and the connection closes, when another
//	                    approve is connected or the session holds no questions (foreground)
//	approve -> session: {"id":N,"allow":true|false}

// question is a confirmation request of a call that waits for an answer.
type question struct {
	id       int
	message  string
	answer   chan bool     // receives the answer; capacity 1
	finished chan struct{} // closed when the call stops waiting
	taken    bool          // an answer was delivered (guarded by approver.mu)
}

// approver holds the questions of a detached session until backscratcher session approve
// answers them.
type approver struct {
	timeout time.Duration

	mu       sync.Mutex
	queue    []*question
	attached bool // an approve connection is being served
	nextID   int
	wake     chan struct{} // signals a new question to the attached approve; capacity 1
}

func newApprover(timeout time.Duration) *approver {
	if timeout <= 0 {
		timeout = approveTimeout
	}
	return &approver{timeout: timeout, wake: make(chan struct{}, 1)}
}

// confirm holds the question until an approve answers, the timeout passes or the call is
// cancelled. It is the confirm function of a detached session.
func (a *approver) confirm(ctx context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error) {
	q := &question{message: params.Message, answer: make(chan bool, 1), finished: make(chan struct{})}
	a.mu.Lock()
	a.nextID++
	q.id = a.nextID
	a.queue = append(a.queue, q)
	a.mu.Unlock()
	select {
	case a.wake <- struct{}{}:
	default:
	}
	defer func() {
		a.mu.Lock()
		for i, e := range a.queue {
			if e == q {
				a.queue = append(a.queue[:i], a.queue[i+1:]...)
				break
			}
		}
		a.mu.Unlock()
		close(q.finished)
	}()
	timer := time.NewTimer(a.timeout)
	defer timer.Stop()
	select {
	case ok := <-q.answer:
		if ok {
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
		}
		return &mcp.ElicitResult{Action: "decline"}, nil
	case <-timer.C:
		return nil, fmt.Errorf("this tool needs the user's confirmation, but nobody answered within %s. Ask the user to run backscratcher session approve in a terminal, then call the tool again", a.timeout)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// next returns the oldest question that has not been answered, or nil.
func (a *approver) next() *question {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, q := range a.queue {
		if !q.taken {
			return q
		}
	}
	return nil
}

// deliver hands the answer to the call that waits for q.
func (a *approver) deliver(q *question, allow bool) {
	a.mu.Lock()
	q.taken = true
	a.mu.Unlock()
	select {
	case q.answer <- allow:
	default:
	}
}

// approveAnswer is a line an approve client sends.
type approveAnswer struct {
	ID    int  `json:"id"`
	Allow bool `json:"allow"`
}

// serve serves one approve connection until it closes or ctx ends. br holds what was read from
// conn after the request line.
func (a *approver) serve(ctx context.Context, conn net.Conn, br *bufio.Reader) {
	a.mu.Lock()
	if a.attached {
		a.mu.Unlock()
		_ = writeJSONLine(conn, map[string]string{"error": "another backscratcher session approve is already running for this session"})
		return
	}
	a.attached = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.attached = false
		a.mu.Unlock()
	}()
	if writeJSONLine(conn, map[string]string{"approve": "ready"}) != nil {
		return
	}

	quit := make(chan struct{})
	defer close(quit)
	answers := make(chan approveAnswer)
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		for {
			line, err := br.ReadBytes('\n')
			if err != nil {
				return
			}
			var ans approveAnswer
			if json.Unmarshal(line, &ans) != nil {
				continue
			}
			select {
			case answers <- ans:
			case <-quit:
				return
			}
		}
	}()

	for {
		q := a.next()
		if q == nil {
			select {
			case <-a.wake:
				continue
			case <-gone:
				return
			case <-ctx.Done():
				return
			}
		}
		if writeJSONLine(conn, map[string]any{"id": q.id, "message": q.message}) != nil {
			return
		}
	wait:
		for {
			select {
			case ans := <-answers:
				if ans.ID == q.id {
					a.deliver(q, ans.Allow)
					break wait
				}
			case <-q.finished:
				if writeJSONLine(conn, map[string]int{"withdraw": q.id}) != nil {
					return
				}
				break wait
			case <-gone:
				return
			case <-ctx.Done():
				return
			}
		}
	}
}

// approveMain runs backscratcher session approve.
func approveMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher session approve", approveUsage)
	fs.Interleave = true
	name := fs.String("session", "", sessionHelp)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	if !isTerminalFile(cio.Stdin) || !isTerminalFile(cio.Stdout) {
		return fs.Fail(cio, "session approve needs a terminal on standard input and standard output: the answer must come from the user, not from a command the agent runs")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return approveRun(ctx, Name(*name), cio.Stdin, cio.Stdout, cio.Stderr)
}

// isTerminalFile reports whether v is a terminal file.
func isTerminalFile(v any) bool {
	f, ok := v.(*os.File)
	return ok && f != nil && term.IsTerminal(f)
}

// approveRun connects to the session and asks the user each question that arrives, reading the
// answers from in and writing the questions to out. Cancelling ctx stands for Ctrl+C.
func approveRun(ctx context.Context, name string, in io.Reader, out, stderr io.Writer) int {
	conn, err := Dial(name)
	if err != nil {
		return failure(stderr, err)
	}
	defer conn.Close()
	if err := writeJSONLine(conn, map[string]string{controlKey: "approve"}); err != nil {
		return failure(stderr, err)
	}
	type message struct {
		Approve  string `json:"approve"`
		Error    string `json:"error"`
		ID       int    `json:"id"`
		Message  string `json:"message"`
		Withdraw int    `json:"withdraw"`
	}
	messages := make(chan message)
	go func() {
		defer close(messages)
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadBytes('\n')
			if err != nil {
				return
			}
			var m message
			if json.Unmarshal(line, &m) != nil {
				continue
			}
			select {
			case messages <- m:
			case <-ctx.Done():
				return
			}
		}
	}()
	first, ok := <-messages
	switch {
	case !ok:
		return failure(stderr, fmt.Errorf("session %q closed the connection", name))
	case first.Error != "":
		return failure(stderr, errors.New(first.Error))
	case first.Approve != "ready":
		return failure(stderr, fmt.Errorf("session %q: unexpected answer to the approve request", name))
	}
	fmt.Fprintf(out, "backscratcher: answering the confirmation questions of session %q. Stop with Ctrl+C.\n", name)

	type reply struct {
		id    int
		allow bool
	}
	p := newPrompter(name, in, out)
	replies := make(chan reply)
	var cancelQuestion context.CancelFunc
	var questionID int
	defer func() {
		if cancelQuestion != nil {
			cancelQuestion()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return cmdline.ExitOK
		case m, ok := <-messages:
			if !ok {
				fmt.Fprintf(stderr, "backscratcher: the connection to session %q was lost\n", name)
				return cmdline.ExitNoSession
			}
			switch {
			case m.Withdraw != 0:
				if cancelQuestion != nil && m.Withdraw == questionID {
					cancelQuestion()
				}
			case m.Message != "":
				if cancelQuestion != nil {
					cancelQuestion()
				}
				qctx, cancel := context.WithCancel(ctx)
				cancelQuestion, questionID = cancel, m.ID
				go func(id int, msg string) {
					res, err := p.confirm(qctx, &mcp.ElicitParams{Message: msg})
					if err != nil {
						return
					}
					select {
					case replies <- reply{id, res.Action == "accept"}:
					case <-qctx.Done():
					}
				}(m.ID, m.Message)
			}
		case r := <-replies:
			if err := writeJSONLine(conn, approveAnswer{ID: r.id, Allow: r.allow}); err != nil {
				return failure(stderr, err)
			}
		}
	}
}
