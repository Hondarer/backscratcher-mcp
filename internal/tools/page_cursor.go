package tools

import (
	"container/heap"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// A cursor can contain a redacted path. Seal the position with a process-local
// key, authenticating the tool, version and query without retaining walk state.
var pageBox = sync.OnceValue(func() cipher.AEAD {
	var key [32]byte
	rand.Read(key[:])
	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return box
})

type pageKey struct {
	Path  string
	Kind  fs.FileMode
	Mtime time.Time
}

func (k pageKey) compare(b pageKey) int {
	if v := b.Mtime.Compare(k.Mtime); v != 0 {
		return v
	}
	if k.Path == b.Path {
		return 0
	}
	if walkLess(k.Path, b.Path) {
		return -1
	}
	return 1
}
func (k pageKey) before(b pageKey) bool { return k.compare(b) < 0 }

type pagePosition struct {
	Path   []byte // preserve even non-UTF-8 filenames
	Kind   fs.FileMode
	Mtime  time.Time
	Offset int
}

type pageResume struct {
	query         []byte
	start, last   pageKey
	base, lastPos int
	unchanged     bool
}

func openPage(token string, offset int, tool string, filter any) (*pageResume, error) {
	query, err := json.Marshal(filter)
	if err != nil {
		return nil, err
	}
	r := &pageResume{query: append([]byte("page-v1:"+tool+":"), query...), unchanged: token == ""}
	if token == "" {
		return r, nil
	}
	if offset != 0 {
		return nil, failure.Errorf(failure.Invalid, "cursor and offset cannot be used together")
	}
	invalid := failure.Errorf(failure.Invalid, "invalid cursor or different query; pass next_cursor unchanged on the same target")
	if len(token) > 512<<10 || strings.ContainsAny(token, "\r\n") {
		return nil, invalid
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(data) < pageBox().Overhead() {
		return nil, invalid
	}
	raw, err := pageBox().Open(nil, nil, data, r.query)
	var p pagePosition
	if err != nil || json.Unmarshal(raw, &p) != nil || len(p.Path) == 0 || p.Offset < 1 {
		return nil, invalid
	}
	r.start = pageKey{string(p.Path), p.Kind, p.Mtime}
	r.base = p.Offset
	return r, nil
}

// skip never opens a path from a token. Descend into ancestors of the boundary
// and into the boundary itself if it is a directory.
func (r *pageResume) skip(k pageKey, dir bool) (bool, error) {
	if r.start.Path == "" {
		return false, nil
	}
	if k.Path == r.start.Path {
		r.unchanged = k.Kind == r.start.Kind
		return true, nil
	}
	if !walkLess(k.Path, r.start.Path) {
		return false, nil
	}
	if dir && !strings.HasPrefix(r.start.Path, k.Path+"/") {
		return true, fs.SkipDir
	}
	return true, nil
}

func (r *pageResume) afterTime(k pageKey) bool {
	if r.start.Path == "" {
		return true
	}
	if r.start.Path == k.Path {
		r.unchanged = k.Kind == r.start.Kind && k.Mtime.Equal(r.start.Mtime)
	}
	return r.start.before(k)
}

func (r *pageResume) finish(pg *pager) (token, warning string, next int) {
	if !r.unchanged {
		warning = "position_changed"
	}
	if !pg.truncated {
		return
	}
	next = r.base + pg.next()
	pos := pagePosition{[]byte(r.last.Path), r.last.Kind, r.last.Mtime, r.base + r.lastPos}
	raw, err := json.Marshal(pos)
	if err != nil {
		return
	}
	token = base64.RawURLEncoding.EncodeToString(pageBox().Seal(nil, nil, raw, r.query))
	return
}

// The heap root is the worst retained match. The final sort uses the same order.
type found struct {
	path  string
	key   pageKey
	entry FindEntry
}
type bestMatches []found

func (h *bestMatches) consider(f found, keep int) {
	if len(*h) < keep {
		heap.Push(h, f)
	} else if f.key.before((*h)[0].key) {
		(*h)[0] = f
		heap.Fix(h, 0)
	}
}

func (h bestMatches) Len() int           { return len(h) }
func (h bestMatches) Less(i, j int) bool { return h[j].key.before(h[i].key) }
func (h bestMatches) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *bestMatches) Push(v any)        { *h = append(*h, v.(found)) }
func (h *bestMatches) Pop() any          { n := len(*h) - 1; v := (*h)[n]; *h = (*h)[:n]; return v }
