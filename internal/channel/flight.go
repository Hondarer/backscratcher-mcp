package channel

import (
	"cmp"
	"errors"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

// In-flight accounting. The writer records the estimated size of every message it writes (acks
// excepted) in a queue; the peer reports how many messages it has read, and the writer drops that
// many entries. The writer waits while the recorded bytes are at or above the limit. Counting
// messages, not wire bytes, keeps both ends exact without access to the byte stream (the encoding
// of a message on the wire differs from its in-memory size); the sizes only decide when to wait.

const messageOverhead = 64 // estimated JSON-RPC envelope of one message

// msgSize estimates the wire size of msg.
func msgSize(msg jsonrpc.Message) int {
	switch m := msg.(type) {
	case *jsonrpc.Request:
		return messageOverhead + len(m.Method) + len(m.Params)
	case *jsonrpc.Response:
		n := messageOverhead + len(m.Result)
		if m.Error != nil {
			n += len(m.Error.Error())
		}
		return n
	}
	return messageOverhead
}

func (c *Conn) limit() int { return cmp.Or(c.opt.inFlight, inFlightLimit) }

// flightAdd records a message about to be written.
func (c *Conn) flightAdd(n int) {
	c.flightMu.Lock()
	c.flight = append(c.flight, n)
	c.flightBytes += n
	c.sentMsgs++
	c.flightMu.Unlock()
}

// flightAck handles the peer's report that it has read n messages in all.
func (c *Conn) flightAck(n int64) error {
	c.flightMu.Lock()
	if n < c.ackedMsgs || n > c.sentMsgs {
		c.flightMu.Unlock()
		return errors.New("invalid ack")
	}
	drop := int(n - c.ackedMsgs)
	for _, s := range c.flight[:drop] {
		c.flightBytes -= s
	}
	c.flight = c.flight[drop:]
	if len(c.flight) == 0 {
		c.flight = nil // release the backing array of a drained queue
	}
	c.ackedMsgs = n
	c.flightMu.Unlock()
	c.ackAt.Store(nowNano())
	select {
	case c.ackWake <- struct{}{}:
	default:
	}
	return nil
}

// gated reports whether the writer must wait for acks before it writes anything but control frames
// and acks.
func (c *Conn) gated() bool {
	c.flightMu.Lock()
	defer c.flightMu.Unlock()
	return c.flightBytes >= c.limit()
}

// counted is called by the reader after it has handled a message other than an ack. It asks the
// writer for an ack once enough has been read.
func (c *Conn) counted(msg jsonrpc.Message) {
	c.recvMsgs++
	c.recvSince += msgSize(msg)
	if c.recvSince >= min(ackBytes, max(c.limit()/4, 1)) {
		c.recvSince = 0
		c.ackOut.Store(c.recvMsgs)
		c.notify()
	}
}

// nextAck returns an ack frame when the reader has read messages the peer was not told of, or nil.
func (c *Conn) nextAck() jsonrpc.Message {
	n := c.ackOut.Load()
	if n == c.ackSent {
		return nil
	}
	c.ackSent = n
	return notification("ack", Frame{Received: n})
}

// parts splits the encoded form of one MCP message into frames of frameSize.
type parts struct{ rest []byte }

// split returns the parts of msg, or nil when msg is small or cannot be carried as text.
func split(msg jsonrpc.Message) *parts {
	if msgSize(msg) <= splitSize {
		return nil
	}
	b, err := jsonrpc.EncodeMessage(msg)
	if err != nil || !utf8.Valid(b) {
		return nil
	}
	return &parts{rest: b}
}

// next returns the next part and whether it is the last. A part ends on a character boundary, so
// that it survives as a JSON string.
func (p *parts) next() (jsonrpc.Message, bool) {
	n := min(len(p.rest), frameSize)
	for n < len(p.rest) && n > 0 && !utf8.RuneStart(p.rest[n]) {
		n--
	}
	chunk := string(p.rest[:n])
	p.rest = p.rest[n:]
	more := len(p.rest) > 0
	return notification("part", Frame{Data: chunk, More: more}), !more
}
