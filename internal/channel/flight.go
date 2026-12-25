package channel

import (
	"cmp"
	"errors"
)

// In-flight accounting. The writer records the exact wire size of every frame it writes (acks,
// pings and pongs excepted) in a queue; the peer reports how many such frames it has read, and the
// writer drops that many entries. The writer waits while the recorded bytes are at or above the
// limit. Counting frames keeps both ends exact; the sizes decide when to wait.

func (c *Conn) limit() int { return cmp.Or(c.opt.inFlight, inFlightLimit) }

// flightAdd records a frame of n bytes (not an ack, ping or pong) about to be written.
func (c *Conn) flightAdd(n int) {
	c.flightMu.Lock()
	c.flight = append(c.flight, n)
	c.flightBytes += n
	c.sentMsgs++
	c.flightMu.Unlock()
}

// flightAck handles the peer's report that it has read n such frames in all.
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

// gated reports whether the writer must wait for acks before it writes anything but control frames,
// acks, pings and pongs.
func (c *Conn) gated() bool {
	c.flightMu.Lock()
	defer c.flightMu.Unlock()
	return c.flightBytes >= c.limit()
}

// counted is called by the reader after it has handled a frame of n wire bytes other than an ack,
// ping or pong. It asks the writer for an ack once enough has been read.
func (c *Conn) counted(n int) {
	c.recvMsgs++
	c.recvSince += n
	if c.recvSince >= min(ackBytes, max(c.limit()/4, 1)) {
		c.recvSince = 0
		c.ackOut.Store(c.recvMsgs)
		c.notify()
	}
}

// nextAck returns an ack frame when the reader has read frames the peer was not told of.
func (c *Conn) nextAck() (frame, bool) {
	n := c.ackOut.Load()
	if n == c.ackSent {
		return frame{}, false
	}
	c.ackSent = n
	return frame{typ: frameAck, payload: u64(uint64(n))}, true
}

// parts splits the encoded form of one MCP message into frames of frameSize.
type parts struct {
	rest   []byte
	pieces []frame // the parts of a message that was cut and compressed before it was queued
}

// split returns the parts of an MCP frame, or nil when it is small enough to go in one frame.
func split(f frame) *parts {
	if f.pieces != nil {
		return &parts{pieces: f.pieces}
	}
	if len(f.payload) <= splitSize {
		return nil
	}
	return &parts{rest: f.payload}
}

// next returns the next part and whether it is the last.
func (p *parts) next() (frame, bool) {
	if p.pieces != nil {
		f := p.pieces[0]
		p.pieces = p.pieces[1:]
		return f, len(p.pieces) == 0
	}
	n := min(len(p.rest), frameSize)
	f := frame{typ: frameMCPPart, payload: p.rest[:n]}
	p.rest = p.rest[n:]
	more := len(p.rest) > 0
	if more {
		f.flags = flagMore
	}
	return f, !more
}
