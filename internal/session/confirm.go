package session

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/term"
)

// prompter asks the user in the terminal of a foreground session whether a tool may run.
//
// The answer must come from the user. backscratcher call is run by the agent itself, so the
// session never takes the answer from its clients (see bridge.Local).
//
// A detached session has no terminal. It holds the question for backscratcher session approve,
// which asks through this prompter in a terminal of its own (approve.go). That keeps the rule: the
// answer comes from the terminal where the user types, never from a call client.
//
// Only a line typed after the question was shown is an answer. A line typed earlier (to ssh's
// password prompt that the user expected, say) must not approve a call that the user has not seen:
// the terminal's pending input is discarded before the question, and a line that was read before
// the question was shown is dropped, whatever its position in what has been read.
type prompter struct {
	in    io.Reader
	out   io.Writer
	name  string
	flush func() // discards the input the terminal has received but nobody has read; nil if there is none

	mu    sync.Mutex // one question at a time
	once  sync.Once
	lines chan typedLine
}

// typedLine is a line of input and when its first byte was read.
type typedLine struct {
	text string
	at   time.Time
}

func newPrompter(name string, in io.Reader, out io.Writer) *prompter {
	p := &prompter{in: in, out: out, name: name}
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		p.flush = func() { term.FlushInput(f) }
	}
	return p
}

// start reads lines in the background. Reading starts with the first question, not with the
// session, because until then the terminal belongs to ssh (host key and password prompts).
func (p *prompter) start() {
	p.lines = make(chan typedLine)
	go func() {
		defer close(p.lines)
		buf := make([]byte, 4096)
		var pending []byte
		var since time.Time // when the first byte of pending was read
		for {
			n, err := p.in.Read(buf)
			at := time.Now()
			if n > 0 {
				if len(pending) == 0 {
					since = at
				}
				pending = append(pending, buf[:n]...)
				for {
					i := bytes.IndexByte(pending, '\n')
					if i < 0 {
						break
					}
					p.lines <- typedLine{text: strings.TrimRight(string(pending[:i]), "\r"), at: since}
					pending = pending[i+1:]
					since = at // What is left of this read was read at the same time.
				}
			}
			if err != nil {
				return
			}
		}
	}()
}

// confirm shows the target's question and waits for y or n. Anything but y or yes declines;
// a cancelled call withdraws its question.
func (p *prompter) confirm(ctx context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.discard()
	p.once.Do(p.start)
	shown := time.Now()
	fmt.Fprintf(p.out, "\n[backscratcher session %s] %s\nAllow? [y/N]: ", p.name, params.Message)
	for {
		select {
		case l, ok := <-p.lines:
			if !ok {
				fmt.Fprintln(p.out, "Declined.")
				return &mcp.ElicitResult{Action: "decline"}, nil
			}
			if l.at.Before(shown) {
				continue // Typed before the question: not an answer to it.
			}
			switch strings.ToLower(strings.TrimSpace(l.text)) {
			case "y", "yes":
				return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
			}
			fmt.Fprintln(p.out, "Declined.")
			return &mcp.ElicitResult{Action: "decline"}, nil
		case <-ctx.Done():
			fmt.Fprintln(p.out, "(withdrawn: the call was cancelled)")
			return nil, ctx.Err()
		}
	}
}

// discard drops the input that was typed while no question was shown: what the terminal holds
// unread, and the lines already read and waiting to be taken.
func (p *prompter) discard() {
	if p.flush != nil {
		p.flush()
	}
	for p.lines != nil {
		select {
		case _, ok := <-p.lines:
			if !ok {
				return
			}
		default:
			return
		}
	}
}
