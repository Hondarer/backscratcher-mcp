package tools

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// progressInterval is the minimum interval between progress notifications.
const progressInterval = time.Second

// progress sends notifications/progress when the client provides a progressToken (no-op when nil).
type progress struct {
	ctx   context.Context
	ss    *mcp.ServerSession
	token any
	send  func(context.Context, *mcp.ProgressNotificationParams) error // replaces ss.NotifyProgress; set by tests

	mu    sync.Mutex
	last  time.Time
	count float64
	mask  func(string) string
}

func newProgress(ctx context.Context, req *mcp.CallToolRequest) *progress {
	if req == nil || req.Params == nil || req.Session == nil {
		return nil
	}
	token := req.Params.GetProgressToken()
	if token == nil {
		return nil
	}
	return &progress{ctx: ctx, ss: req.Session, token: token}
}

func (d *Deps) progress(ctx context.Context, req *mcp.CallToolRequest) *progress {
	p := newProgress(ctx, req)
	if p != nil {
		p.mask = d.redact
	}
	return p
}

// report sends a progress notification, rate-limited to progressInterval unless force is true.
// If value <= 0, the notification count is used as the progress value.
func (p *progress) report(value, total float64, msg string, force bool) {
	if p == nil {
		return
	}
	p.mu.Lock()
	now := time.Now()
	if !force && now.Sub(p.last) < progressInterval {
		p.mu.Unlock()
		return
	}
	p.last = now
	p.count++
	if value <= 0 {
		value = p.count
	}
	p.mu.Unlock()
	if p.mask != nil {
		msg = p.mask(msg)
	}
	params := &mcp.ProgressNotificationParams{ProgressToken: p.token, Progress: value, Total: total, Message: msg}
	if p.send != nil {
		_ = p.send(p.ctx, params)
		return
	}
	_ = p.ss.NotifyProgress(p.ctx, params)
}

// outputProgress periodically reports the amount of output and the last line of a running command as progress.
type outputProgress struct {
	p     *progress
	out   textenc.Choice // how the command's output is decoded, as for its result
	start time.Time

	mu    sync.Mutex
	bytes int64
	tail  []byte
	stop  chan struct{}
}

// watchOutput starts periodic notifications if p is not nil. Feed the command's raw output to the returned
// tap and call stop when done. out is the output encoding of the command, so that the last line is
// shown as the result will show it.
func watchOutput(p *progress, out textenc.Choice) (tap func([]byte), stop func()) {
	if p == nil {
		return nil, func() {}
	}
	o := &outputProgress{p: p, out: out, start: time.Now(), stop: make(chan struct{})}
	go o.loop()
	var once sync.Once
	return o.write, func() { once.Do(func() { close(o.stop) }) }
}

func (o *outputProgress) write(b []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.bytes += int64(len(b))
	o.tail = append(o.tail, b...)
	if len(o.tail) > 4096 {
		o.tail = o.tail[len(o.tail)-4096:]
	}
}

func (o *outputProgress) loop() {
	t := time.NewTicker(progressInterval)
	defer t.Stop()
	for {
		select {
		case <-o.stop:
			return
		case <-t.C:
			o.mu.Lock()
			msg := fmt.Sprintf("running %s, %d bytes of output", time.Since(o.start).Round(time.Second), o.bytes)
			if l := lastLine(o.decodeTail()); l != "" {
				msg += "; last line: " + l
			}
			o.mu.Unlock()
			o.p.report(time.Since(o.start).Seconds(), 0, msg, true)
		}
	}
}

// decodeTail converts the end of the raw output to UTF-8 as the result will be: valid UTF-8 as it is
// when the encoding is automatic, otherwise through the output encoding. For an ASCII-compatible
// encoding only the last line is decoded, so that the decoder starts at the start of a character.
func (o *outputProgress) decodeTail() []byte {
	b := o.tail
	if o.out.Enc.Name == "" || o.out.Enc.ASCIICompatible() {
		b = bytes.TrimRight(b, "\r\n\t ")
		if i := bytes.LastIndexByte(b, '\n'); i >= 0 {
			b = b[i+1:]
		}
	}
	s, _ := o.out.DecodeLine(b)
	return []byte(s)
}

// lastLine returns the last non-empty line of the output, shortened for display.
func lastLine(b []byte) string {
	s := strings.ToValidUTF8(string(b), "?")
	s, _ = stripTerminal(s)
	lines := strings.Split(strings.TrimRight(s, "\r\n\t "), "\n")
	l := strings.TrimSpace(lines[len(lines)-1])
	if utf8.RuneCountInString(l) > 200 {
		l = string([]rune(l)[:200]) + "..."
	}
	return l
}

// watchWait reports the elapsed time of a wait of the given length once per progressInterval
// until the returned stop function is called. It does nothing when p is nil.
func watchWait(p *progress, wait time.Duration) (stop func()) {
	if p == nil {
		return func() {}
	}
	start := time.Now()
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		t := time.NewTicker(progressInterval)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				elapsed := min(time.Since(start), wait)
				p.report(elapsed.Seconds(), wait.Seconds(), fmt.Sprintf("waiting for output, %s of %s", elapsed.Round(time.Second), wait), true)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			<-finished
		})
	}
}
