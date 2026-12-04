package channel

import (
	"io"
	"sync/atomic"
	"time"
)

// meterChunk is the largest piece a metered writer passes down at once, so that a long write shows
// progress while it goes on.
const meterChunk = 64 << 10

// Meter counts the bytes written to the connection under a channel and when the last piece went
// through. The channel uses it to share the connection between MCP and stream data by bytes, and
// to tell a slow write, which goes on, from a stuck one, which ends the session.
type Meter struct {
	written  atomic.Int64
	progress atomic.Int64 // UnixNano of the last piece written
}

// Wrap returns a writer that passes writes to w in pieces of at most 64 KiB and counts them.
func (m *Meter) Wrap(w io.Writer) io.Writer { return &meteredWriter{w: w, m: m} }

// Written returns the bytes written so far.
func (m *Meter) Written() int64 { return m.written.Load() }

// progressed returns when the last piece was written (zero if none was).
func (m *Meter) progressed() int64 { return m.progress.Load() }

type meteredWriter struct {
	w io.Writer
	m *Meter
}

func (mw *meteredWriter) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		n, err := mw.w.Write(p[:min(len(p), meterChunk)])
		total, p = total+n, p[n:]
		mw.m.written.Add(int64(n))
		mw.m.progress.Store(time.Now().UnixNano())
		if err != nil {
			return total, err
		}
	}
	return total, nil
}
