package session

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeTTY is a terminal's input queue: what the user typed and nobody has read yet. flush discards it,
// as tcflush does.
type fakeTTY struct {
	mu     sync.Mutex
	cond   *sync.Cond
	buf    []byte
	closed bool
}

func newFakeTTY() *fakeTTY {
	t := &fakeTTY{}
	t.cond = sync.NewCond(&t.mu)
	return t
}

func (t *fakeTTY) type_(s string) {
	t.mu.Lock()
	t.buf = append(t.buf, s...)
	t.mu.Unlock()
	t.cond.Broadcast()
}

func (t *fakeTTY) Read(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for len(t.buf) == 0 && !t.closed {
		t.cond.Wait()
	}
	if len(t.buf) == 0 {
		return 0, io.EOF
	}
	n := copy(p, t.buf)
	t.buf = t.buf[n:]
	return n, nil
}

func (t *fakeTTY) flush() {
	t.mu.Lock()
	t.buf = nil
	t.mu.Unlock()
}

func (t *fakeTTY) unread() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.buf)
}

func (t *fakeTTY) close() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
	t.cond.Broadcast()
}

// ask runs a question in the background and returns its answer channel.
func ask(p *prompter) <-chan string {
	res := make(chan string, 1)
	go func() {
		r, err := p.confirm(context.Background(), &mcp.ElicitParams{Message: "remove it?"})
		switch {
		case err != nil:
			res <- "error"
		default:
			res <- r.Action
		}
	}()
	return res
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !cond(); {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// settle gives the reader time to note when it read what the fake terminal handed over (it does so just\n// after Read returns, and the test cannot see that moment).\nfunc settle() { time.Sleep(100 * time.Millisecond) }\n\nfunc expect(t *testing.T, res <-chan string, want string) {
	t.Helper()
	select {
	case got := <-res:
		if got != want {
			t.Fatalf("answer = %q, want %q", got, want)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("no answer; wanted %q", want)
	}
}

// A "y" typed before the first question (for ssh's prompt that the user expected, say) is not an answer.
func TestConfirmIgnoresInputTypedBeforeTheFirstQuestion(t *testing.T) {
	tty := newFakeTTY()
	t.Cleanup(tty.close)
	out := &syncBuffer{}
	p := newPrompter("c", tty, out)
	p.flush = tty.flush
	tty.type_("y\ny\n")

	res := ask(p)
	waitFor(t, "the question", func() bool { return strings.Contains(out.String(), "Allow?") })
	select {
	case got := <-res:
		t.Fatalf("the question was answered by input typed before it: %q", got)
	case <-time.After(150 * time.Millisecond):
	}
	tty.type_("n\n")
	expect(t, res, "decline")
}

// Lines that were already read (several typed at once) while no question was shown are dropped, so the
// second of them does not answer the next question.
func TestConfirmIgnoresLinesReadBeforeTheQuestion(t *testing.T) {
	tty := newFakeTTY()
	t.Cleanup(tty.close)
	out := &syncBuffer{}
	p := newPrompter("c", tty, out)
	p.flush = tty.flush

	// First question, answered normally. The reader is now running.
	res := ask(p)
	waitFor(t, "the first question", func() bool { return strings.Contains(out.String(), "Allow?") })
	tty.type_("y\n")
	expect(t, res, "accept")

	// While no question is shown, the user types several lines. The reader takes them in one read.
	tty.type_("y\ny\ny\n")
	waitFor(t, "the reader to read the typed lines", func() bool { return tty.unread() == 0 })
	settle()

	res = ask(p)
	waitFor(t, "the second question", func() bool { return strings.Count(out.String(), "Allow?") == 2 })
	select {
	case got := <-res:
		t.Fatalf("the question was answered by a line read before it: %q", got)
	case <-time.After(150 * time.Millisecond):
	}
	tty.type_("n\n")
	expect(t, res, "decline")
}

// A partial line typed before the question and finished after it is still a line typed before it.
func TestConfirmIgnoresAPartialLineFromBeforeTheQuestion(t *testing.T) {
	tty := newFakeTTY()
	t.Cleanup(tty.close)
	out := &syncBuffer{}
	p := newPrompter("c", tty, out)
	p.flush = func() {} // The terminal had already handed the text over.

	res := ask(p)
	waitFor(t, "the first question", func() bool { return strings.Contains(out.String(), "Allow?") })
	tty.type_("n\n")
	expect(t, res, "decline")

	tty.type_("y") // No line break: the line stays unfinished.
	waitFor(t, "the reader to read the partial line", func() bool { return tty.unread() == 0 })
	settle()
	res = ask(p)
	waitFor(t, "the second question", func() bool { return strings.Count(out.String(), "Allow?") == 2 })
	tty.type_("\n")
	select {
	case got := <-res:
		t.Fatalf("a line started before the question answered it: %q", got)
	case <-time.After(150 * time.Millisecond):
	}
	tty.type_("y\n")
	expect(t, res, "accept")
}

func TestConfirmEndOfInputDeclines(t *testing.T) {
	tty := newFakeTTY()
	out := &syncBuffer{}
	p := newPrompter("c", tty, out)
	p.flush = tty.flush
	res := ask(p)
	waitFor(t, "the question", func() bool { return strings.Contains(out.String(), "Allow?") })
	tty.close()
	expect(t, res, "decline")
}
