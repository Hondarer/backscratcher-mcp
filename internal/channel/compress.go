package channel

import (
	"slices"
	"sync/atomic"

	"github.com/klauspost/compress/zstd"
)

// Compression of frame payloads (see docs/ja/development.md, "チャネルの圧縮と量の数え方").
//
// Each payload of an MCP, MCP_PART or DATA frame is compressed on its own with zstd, so that no
// context is shared between frames: what an attacker can infer from a compressed size is limited
// to one frame, and the sender can compress before it queues the frame, which keeps the in-flight
// limit, the fair share between MCP and data (Meter) and the write stall watch on wire bytes. The
// stream windows count the decompressed bytes, because they bound what the receiver buffers.

// Compression levels, as named in the hello and on the command line.
const (
	CompressFastest = "fastest"
	CompressDefault = "default"
	CompressBetter  = "better"
)

// CompressionMethod is the only method of compression.
const CompressionMethod = "zstd"

// Reasons a connection does not compress. The bridge shows them (log and session status).
const (
	ReasonCompressOff       = "--compress off"
	ReasonCompressOld       = "the target does not support compression (older backscratcher)"
	ReasonCompressRefused   = "the target refuses compression (--no-compress)"
	ReasonCompressNoCommon  = "no common method"
	refusedNoCompress       = "--no-compress"
	refusedNoCommon         = "no common method"
	defaultCompressMinBytes = 256
)

// flagCompressed on an MCP, MCP_PART or DATA frame tells that the payload is a zstd frame.
const flagCompressed byte = 0x02

// encoderWindow covers the largest independently compressed payload. splitSize is
// already a power of two, as required by zstd.
const encoderWindow = splitSize

// decoderMemory bounds the memory and the window of the zstd decoder (decompression bombs).
const decoderMemory = maxMessage

// CompressionHello is the compression field of a hello. The bridge asks with Methods and Level;
// the target answers with Method (accepted) or Refused (the reason). The field is not a feature
// name: a peer that predates it ignores the field, and a feature it does not know would fail the
// negotiation.
type CompressionHello struct {
	Methods []string `json:"methods,omitempty"`
	Level   string   `json:"level,omitempty"`
	Method  string   `json:"method,omitempty"`
	Refused string   `json:"refused,omitempty"`
}

// CompressionStats counts the payload bytes of MCP, MCP_PART and DATA frames before compression
// (as decompressed) and on the wire. One value can be shared by the connections of a session, so
// that the totals continue across a reconnect.
type CompressionStats struct {
	sent, sentWire, received, receivedWire atomic.Int64
}

// CompressionStatus is the state of compression of a connection with the totals of its stats.
type CompressionStatus struct {
	Method            string `json:"method" jsonschema:"zstd, or none when the channel does not compress"`
	Level             string `json:"level,omitempty" jsonschema:"fastest, default or better, when compressing"`
	Reason            string `json:"reason,omitempty" jsonschema:"why the channel does not compress"`
	SentBytes         int64  `json:"sent_bytes" jsonschema:"payload bytes sent in MCP, MCP_PART and DATA frames before compression"`
	SentWireBytes     int64  `json:"sent_wire_bytes" jsonschema:"the same payloads as sent on the wire"`
	ReceivedBytes     int64  `json:"received_bytes" jsonschema:"payload bytes received in MCP, MCP_PART and DATA frames after decompression"`
	ReceivedWireBytes int64  `json:"received_wire_bytes" jsonschema:"the same payloads as received on the wire"`
}

// Snapshot returns the totals in a status with no method.
func (s *CompressionStats) Snapshot() CompressionStatus {
	return CompressionStatus{
		SentBytes: s.sent.Load(), SentWireBytes: s.sentWire.Load(),
		ReceivedBytes: s.received.Load(), ReceivedWireBytes: s.receivedWire.Load(),
	}
}

// compression is the per-connection state; enc and dec are nil when the connection does not
// compress. EncodeAll and DecodeAll may be called concurrently.
type compression struct {
	enc    *zstd.Encoder
	dec    *zstd.Decoder
	level  string
	reason string
	min    int
	stats  *CompressionStats
}

func newCompression(opt Options) *compression {
	z := &compression{stats: opt.CompressionStats, min: defaultCompressMinBytes}
	if opt.compressMin > 0 {
		z.min = opt.compressMin
	}
	if z.stats == nil {
		z.stats = &CompressionStats{}
	}
	return z
}

// normalizeLevel returns a known level, or the default for a level this version does not know.
func normalizeLevel(level string) string {
	switch level {
	case CompressFastest, CompressDefault, CompressBetter:
		return level
	}
	return CompressDefault
}

// use turns compression on at level.
func (z *compression) use(level string) {
	z.level = normalizeLevel(level)
	lv := zstd.SpeedDefault
	switch z.level {
	case CompressFastest:
		lv = zstd.SpeedFastest
	case CompressBetter:
		lv = zstd.SpeedBetterCompression
	}
	z.enc, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(lv), zstd.WithEncoderConcurrency(4), zstd.WithWindowSize(encoderWindow))
	z.dec, _ = zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(decoderMemory), zstd.WithDecoderMaxWindow(decoderMemory))
}

func (z *compression) active() bool { return z != nil && z.enc != nil }

// pack compresses the payload of f (an MCP, MCP_PART or DATA frame) when that pays, and counts it.
func (z *compression) pack(f frame) frame {
	if z == nil {
		return f
	}
	raw := len(f.payload)
	if z.active() && raw >= z.min {
		if out := z.enc.EncodeAll(f.payload, make([]byte, 0, raw/2+16)); len(out) < raw {
			f.flags |= flagCompressed
			f.payload = out
		}
	}
	z.stats.sent.Add(int64(raw))
	z.stats.sentWire.Add(int64(len(f.payload)))
	return f
}

// unpack returns f with its payload decompressed when it is marked, and counts it. The
// decompressed size may not exceed limit.
func (z *compression) unpack(f frame, limit int) (frame, error) {
	if z == nil {
		return f, nil
	}
	wire := len(f.payload)
	if f.flags&flagCompressed != 0 {
		if !z.active() {
			return f, protocolf("compressed frame type %#x without negotiated compression", f.typ)
		}
		var h zstd.Header
		if err := h.Decode(f.payload); err != nil || !h.HasFCS || h.FrameContentSize == 0 || h.FrameContentSize > uint64(limit) {
			return f, protocolf("invalid compressed payload in frame type %#x", f.typ)
		}
		out, err := z.dec.DecodeAll(f.payload, make([]byte, 0, int(h.FrameContentSize)))
		if err != nil || len(out) == 0 || len(out) > limit {
			return f, protocolf("invalid compressed payload in frame type %#x", f.typ)
		}
		f.payload, f.flags = out, f.flags&^flagCompressed
	}
	z.stats.received.Add(int64(len(f.payload)))
	z.stats.receivedWire.Add(int64(wire))
	return f, nil
}

// decompressedLimit is the largest decompressed payload of a frame type.
func decompressedLimit(typ byte) int {
	if typ == frameMCP {
		return maxMessage
	}
	return frameSize
}

// status returns the state with the totals of the stats.
func (z *compression) status() CompressionStatus {
	if z == nil {
		return CompressionStatus{Method: "none"}
	}
	st := z.stats.Snapshot()
	if z.active() {
		st.Method, st.Level = CompressionMethod, z.level
	} else {
		st.Method, st.Reason = "none", z.reason
	}
	return st
}

// compressMCP compresses the encoded MCP message b. A message above splitSize is cut into parts
// first, as it would be on the wire, and each part is compressed; the frame carries the parts and
// the writer sends them one by one between other traffic.
func (z *compression) compressMCP(b []byte) frame {
	if !z.active() || len(b) <= splitSize {
		return z.pack(frame{typ: frameMCP, payload: b})
	}
	var pieces []frame
	for rest := b; len(rest) > 0; {
		n := min(len(rest), frameSize)
		f := frame{typ: frameMCPPart, payload: rest[:n]}
		if rest = rest[n:]; len(rest) > 0 {
			f.flags = flagMore
		}
		pieces = append(pieces, z.pack(f))
	}
	return frame{typ: frameMCP, pieces: pieces}
}

// bridgeNegotiated applies the target's answer to what the bridge asked for (level, "" for none).
func (z *compression) bridgeNegotiated(level string, answer *CompressionHello) {
	switch {
	case level == "":
		z.reason = ReasonCompressOff
	case answer == nil:
		z.reason = ReasonCompressOld
	case answer.Method == CompressionMethod:
		z.use(level)
	case answer.Refused == refusedNoCompress:
		z.reason = ReasonCompressRefused
	default:
		z.reason = ReasonCompressNoCommon
	}
}

// targetAnswer decides on the bridge's request and returns the answer for the target's hello (nil
// when the bridge did not ask).
func (z *compression) targetAnswer(opt Options, ask *CompressionHello) *CompressionHello {
	if ask == nil {
		return nil
	}
	switch {
	case opt.NoCompress:
		z.reason = ReasonCompressRefused
		return &CompressionHello{Refused: refusedNoCompress}
	case !slices.Contains(ask.Methods, CompressionMethod):
		z.reason = ReasonCompressNoCommon
		return &CompressionHello{Refused: refusedNoCommon}
	}
	z.use(ask.Level)
	return &CompressionHello{Method: CompressionMethod}
}
