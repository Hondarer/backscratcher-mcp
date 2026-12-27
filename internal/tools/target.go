package tools

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
)

// Target binding has two layers.
//
// The confirmation fingerprint is signed into the elicitation state. The user
// approves the targets as they were when asked. On the retry the same snapshot
// is taken again; any difference rejects the call and the nonce is spent, so
// the client must ask again about the current targets. The fingerprint is part
// of the HMAC input, and the bytes that were signed are carried in the state,
// so editing either the state or the arguments fails the signature.
//
// The snapshot is an Lstat of each write path and entry path. Symbolic links
// are not followed: a link records its own identity, its size, its mtime and
// the Readlink text. Size and mtime are kept only for regular files and
// symbolic links. A directory's mtime changes when its entries change, which
// is not a change of the directory the user named.
//
// Separately, after checkPolicy and in the same call, the identity of each
// target is recorded and checked again immediately before the operation, with
// or without confirmation. Write paths go through CheckWrite, which resolves
// symbolic links, so the recorded identity is the file the write will change
// (the link target), not the link. An atomic replace through a link that
// itself did not change therefore still matches. Entry paths go through
// CheckWriteEntry and are recorded with Lstat, without following.
//
// That check does not cover a parent directory being replaced, nor the moment
// between the check and the system call. Closing either gap needs the openat
// family (openat, renameat, unlinkat) on a directory descriptor held across
// the operation.

// errTargetChecked is returned when a target is not the object that was checked
// in this call. Nothing has been modified yet.
func errTargetChecked(path string) error {
	return failure.Errorf(failure.Changed, "the target %s changed after it was checked; nothing was changed", path)
}

// errTargetConfirm is returned when a target is not the object the user was
// shown. The confirmation nonce has already been consumed.
func errTargetConfirm(path string) error {
	return failure.Errorf(failure.Changed, "the target %s changed while waiting for confirmation; call again to confirm the current target", path)
}

// fileID is the os.SameFile identity of one directory entry: device and inode
// on Unix, volume serial and file index on Windows.
type fileID struct {
	dev, ino          uint64
	vol, idxHi, idxLo uint32
}

type recordedTarget struct {
	arg    string // path from the tool arguments, used in errors
	act    string // path whose identity was recorded (resolved for a write)
	follow bool   // CheckWrite: identity is the resolved object, not a link entry
	exists bool
	kind   string // file, dir, symlink, other, or absent
	id     fileID
}

type targetSet struct {
	by map[string]recordedTarget
}

type targetKey struct{}

// before the handler runs, registerTool stores the set on the context.
func withTargets(ctx context.Context, ts *targetSet) context.Context {
	return context.WithValue(ctx, targetKey{}, ts)
}

func targetsFrom(ctx context.Context) *targetSet {
	ts, _ := ctx.Value(targetKey{}).(*targetSet)
	return ts
}

func (ts *targetSet) get(path string) (recordedTarget, bool) {
	if ts == nil {
		return recordedTarget{}, false
	}
	if rec, ok := ts.by[path]; ok {
		return rec, true
	}
	if c := filepath.Clean(path); c != path {
		rec, ok := ts.by[c]
		return rec, ok
	}
	return recordedTarget{}, false
}

// bindTargets records the identity of every write and entry path after checkPolicy.
// A call that did not go through registerTool has no set, and the checks are skipped.
func bindTargets(ctx context.Context, in any) (context.Context, error) {
	writes, entries := watchedPaths(in)
	ts := &targetSet{by: map[string]recordedTarget{}}
	add := func(path string, follow bool) error {
		rec, err := recordTarget(path, follow)
		if err != nil {
			return err
		}
		for _, key := range pathKeys(path) {
			if _, ok := ts.by[key]; !ok {
				ts.by[key] = rec
			}
		}
		return nil
	}
	for _, p := range writes {
		if err := add(p, true); err != nil {
			return ctx, err
		}
	}
	for _, p := range entries {
		if err := add(p, false); err != nil {
			return ctx, err
		}
	}
	return withTargets(ctx, ts), nil
}

// watchedPaths returns the write paths and then the entry paths of in, in argument
// order, without duplicates or empty paths. The order is the encoding order of
// the confirmation fingerprint.
func watchedPaths(in any) (writes, entries []string) {
	seen := map[string]bool{}
	take := func(paths []string, dst *[]string) {
		for _, p := range paths {
			if p == "" || seen[p] {
				continue
			}
			seen[p] = true
			*dst = append(*dst, p)
		}
	}
	if pa, ok := in.(pathArgs); ok {
		_, w := pa.PathArgs()
		take(w, &writes)
	}
	if ea, ok := in.(entryPathArgs); ok {
		take(ea.EntryPathArgs(), &entries)
	}
	return writes, entries
}

func pathKeys(path string) []string {
	keys := []string{path}
	add := func(s string) {
		for _, k := range keys {
			if k == s {
				return
			}
		}
		keys = append(keys, s)
	}
	if c := filepath.Clean(path); c != path {
		add(c)
	}
	if a, err := filepath.Abs(path); err == nil {
		add(a)
		if c := filepath.Clean(a); c != a {
			add(c)
		}
	}
	return keys
}

func recordTarget(path string, follow bool) (recordedTarget, error) {
	rec := recordedTarget{arg: path, act: path, follow: follow, kind: "absent"}
	dest := path
	exists := false
	if follow {
		var err error
		dest, exists, err = resolveFollow(path)
		if err != nil {
			return recordedTarget{}, err
		}
		rec.act = dest
		if !exists {
			return rec, nil
		}
	}
	fi, err := os.Lstat(dest)
	if errors.Is(err, fs.ErrNotExist) {
		return rec, nil
	}
	if err != nil {
		return recordedTarget{}, err
	}
	rec.exists = true
	rec.kind = kindOf(fi)
	id, err := readIdentity(dest)
	if err != nil {
		return recordedTarget{}, err
	}
	rec.id = id
	return rec, nil
}

// resolveFollow returns the object a CheckWrite operation changes.
// A symbolic link is followed, including a dangling one, whose target does not
// exist yet. A path that does not exist is returned as absent: the write would
// create it there. Intermediate links are followed by the OS during lookup;
// only a final link is walked here.
func resolveFollow(path string) (dest string, exists bool, err error) {
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !isFollowLink(path, fi) {
		return path, true, nil
	}
	if resolved, rerr := filepath.EvalSymlinks(path); rerr == nil {
		fi, lerr := os.Lstat(resolved)
		if lerr != nil {
			return "", false, lerr
		}
		if !isFollowLink(resolved, fi) {
			return resolved, true, nil
		}
		path = resolved
	}
	return resolveDangling(path, 0, map[string]bool{})
}

func resolveDangling(path string, depth int, seen map[string]bool) (string, bool, error) {
	cur := path
	for depth < 40 {
		if seen[cur] {
			return "", false, failure.Errorf(failure.Invalid, "%s: symbolic link loop", path)
		}
		fi, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return cur, false, nil
		}
		if err != nil {
			return "", false, err
		}
		if !isFollowLink(cur, fi) {
			return cur, true, nil
		}
		seen[cur] = true
		target, err := os.Readlink(cur)
		if err != nil {
			return "", false, err
		}
		if !filepath.IsAbs(target) {
			parent, _, err := resolveFollow(filepath.Dir(cur))
			if err != nil {
				return "", false, err
			}
			target = filepath.Join(parent, target)
		}
		cur = filepath.Clean(target)
		depth++
	}
	return "", false, failure.Errorf(failure.Invalid, "%s: symbolic link loop", path)
}

// isFollowLink reports whether a write through path would follow fi.
// On Windows a directory junction is followed like a symbolic link.
func isFollowLink(path string, fi fs.FileInfo) bool {
	if fi.Mode()&fs.ModeSymlink != 0 {
		return true
	}
	if runtime.GOOS != "windows" || fi.Mode()&fs.ModeIrregular == 0 {
		return false
	}
	_, err := os.Readlink(path)
	return err == nil
}

func kindOf(fi fs.FileInfo) string {
	if fi == nil {
		return "absent"
	}
	return fswalk.Kind(fi.Mode())
}

// matchesNow reports whether path still names the recorded object.
func (rec recordedTarget) matchesNow() error {
	dest := rec.act
	exists := rec.exists
	if rec.follow {
		d, ex, err := resolveFollow(rec.arg)
		if err != nil {
			return err
		}
		if ex != rec.exists {
			return errTargetChecked(rec.arg)
		}
		dest, exists = d, ex
	}
	if !exists {
		_, err := os.Lstat(dest)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		return errTargetChecked(rec.arg)
	}
	return sameEntry(dest, rec)
}

func sameEntry(path string, rec recordedTarget) error {
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return errTargetChecked(rec.arg)
	}
	if err != nil {
		return err
	}
	if kindOf(fi) != rec.kind {
		return errTargetChecked(rec.arg)
	}
	id, err := readIdentity(path)
	if err != nil {
		return err
	}
	if id != rec.id {
		return errTargetChecked(rec.arg)
	}
	return nil
}

// guard compares path with the identity recorded for this call.
// It is a no-op when path was not a target (a nested copy, or a direct call).
func guard(ctx context.Context, path string) error {
	rec, ok := targetsFrom(ctx).get(path)
	if !ok {
		return nil
	}
	return rec.matchesNow()
}

// guardRename compares the entry about to be replaced with the recorded identity.
// renameTo may be the resolved target of a symbolic link, which is what an atomic
// replace renames onto when the link itself did not change.
func guardRename(ctx context.Context, argPath, renameTo string) error {
	rec, ok := targetsFrom(ctx).get(argPath)
	if !ok {
		return nil
	}
	if err := rec.matchesNow(); err != nil {
		return err
	}
	exists := rec.exists
	if rec.follow {
		var err error
		_, exists, err = resolveFollow(argPath)
		if err != nil {
			return err
		}
	}
	_, err := os.Lstat(renameTo)
	if errors.Is(err, fs.ErrNotExist) {
		if exists {
			return errTargetChecked(rec.arg)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if !exists {
		return errTargetChecked(rec.arg)
	}
	return sameEntry(renameTo, rec)
}

// guardOpen is the overwrite check for a rename that replaces an existing file
// (net_request_http save): open the path without following a final symlink and
// compare the file descriptor's identity with the record. A missing target must
// still be missing. The descriptor is closed before the rename; the gap after
// that close is the one noted above.
func guardOpen(ctx context.Context, path string) error {
	rec, ok := targetsFrom(ctx).get(path)
	if !ok {
		return nil
	}
	if err := rec.matchesNow(); err != nil {
		return err
	}
	if !rec.exists {
		return nil
	}
	dest := rec.act
	if rec.follow {
		d, exists, err := resolveFollow(rec.arg)
		if err != nil {
			return err
		}
		if !exists {
			return errTargetChecked(rec.arg)
		}
		dest = d
	}
	id, err := identityOpen(dest)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			// Stat already matched. Some files can be replaced but not opened
			// for the descriptor check (mode 0). Do not follow a link instead.
			return nil
		}
		if errors.Is(err, fs.ErrNotExist) || openFollowBlocked(err) {
			return errTargetChecked(rec.arg)
		}
		return err
	}
	if id != rec.id {
		return errTargetChecked(rec.arg)
	}
	return nil
}

// openChecked opens path for writing. When the call recorded an identity, the
// descriptor is opened with O_NOFOLLOW (Windows: FILE_FLAG_OPEN_REPARSE_POINT)
// and its identity is compared before any truncate, so a symlink swapped in
// for the file is not followed and the file is not modified.
func openChecked(ctx context.Context, path string, flag int, perm fs.FileMode) (*os.File, error) {
	rec, ok := targetsFrom(ctx).get(path)
	if !ok {
		return os.OpenFile(path, flag, perm)
	}
	return openRecorded(rec, flag, perm)
}

func openRecorded(rec recordedTarget, flag int, perm fs.FileMode) (*os.File, error) {
	dest := rec.act
	exists := rec.exists
	if rec.follow {
		d, ex, err := resolveFollow(rec.arg)
		if err != nil {
			return nil, err
		}
		if ex != rec.exists {
			return nil, errTargetChecked(rec.arg)
		}
		dest, exists = d, ex
	}
	if !exists {
		// O_EXCL so a file that appeared is left untouched.
		f, err := openNoFollow(dest, (flag&^os.O_TRUNC)|os.O_CREATE|os.O_EXCL, perm)
		if errors.Is(err, fs.ErrExist) || openFollowBlocked(err) {
			return nil, errTargetChecked(rec.arg)
		}
		return f, err
	}
	if flag&os.O_EXCL != 0 {
		// Exclusive create of a file that is still the one we checked fails as
		// it always has, and does not modify it. A different object is refused.
		if err := sameEntry(dest, rec); err != nil {
			return nil, err
		}
		return os.OpenFile(dest, flag, perm)
	}
	if err := sameEntry(dest, rec); err != nil {
		return nil, err
	}
	f, err := openNoFollow(dest, flag&^(os.O_TRUNC|os.O_CREATE|os.O_EXCL), perm)
	if err != nil {
		if openFollowBlocked(err) || errors.Is(err, fs.ErrNotExist) {
			return nil, errTargetChecked(rec.arg)
		}
		return nil, err
	}
	id, err := idFromFile(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	if id != rec.id {
		f.Close()
		return nil, errTargetChecked(rec.arg)
	}
	if flag&os.O_TRUNC != 0 {
		if err := f.Truncate(0); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

// Confirmation fingerprint.

type snap struct {
	path              string
	exists            bool
	kind              string
	dev, ino          uint64
	vol, idxHi, idxLo uint32
	hasMeta           bool
	size              int64
	mtime             int64
	link              string
}

// targetFingerprint is the deterministic encoding of every write and entry path.
// An empty result (no such paths) is still signed, so the state format stays one shape.
func targetFingerprint(in any) ([]byte, error) {
	writes, entries := watchedPaths(in)
	snaps := make([]snap, 0, len(writes)+len(entries))
	for _, p := range writes {
		s, err := snapshotPath(p)
		if err != nil {
			return nil, err
		}
		snaps = append(snaps, s)
	}
	for _, p := range entries {
		s, err := snapshotPath(p)
		if err != nil {
			return nil, err
		}
		snaps = append(snaps, s)
	}
	return encodeSnaps(snaps), nil
}

func snapshotPath(path string) (snap, error) {
	s := snap{path: path, kind: "absent"}
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return snap{}, err
	}
	s.exists = true
	s.kind = kindOf(fi)
	id, err := readIdentity(path)
	if err != nil {
		return snap{}, err
	}
	s.dev, s.ino = id.dev, id.ino
	s.vol, s.idxHi, s.idxLo = id.vol, id.idxHi, id.idxLo
	// Directories are omitted: creating or deleting an entry inside one changes
	// its mtime, and that is not a change of the directory that was named.
	if s.kind == fswalk.KindFile || s.kind == fswalk.KindSymlink {
		s.hasMeta = true
		s.size = fi.Size()
		s.mtime = fi.ModTime().UnixNano()
	}
	if s.kind == fswalk.KindSymlink {
		link, err := os.Readlink(path)
		if err != nil {
			return snap{}, err
		}
		s.link = link
	}
	return s, nil
}

func encodeSnaps(snaps []snap) []byte {
	var b bytes.Buffer
	b.WriteByte(1) // version
	putU32(&b, uint32(len(snaps)))
	for _, s := range snaps {
		putStr(&b, s.path)
		if s.exists {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
		putStr(&b, s.kind)
		putU64(&b, s.dev)
		putU64(&b, s.ino)
		putU32(&b, s.vol)
		putU32(&b, s.idxHi)
		putU32(&b, s.idxLo)
		if s.hasMeta {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
		putU64(&b, uint64(s.size))
		putU64(&b, uint64(s.mtime))
		putStr(&b, s.link)
	}
	return b.Bytes()
}

func diffTargetState(signed, current []byte) (string, bool) {
	if bytes.Equal(signed, current) {
		return "", false
	}
	a, ea := decodeSnaps(signed)
	b, eb := decodeSnaps(current)
	if ea != nil || eb != nil {
		if len(b) > 0 && b[0].path != "" {
			return b[0].path, true
		}
		if len(a) > 0 && a[0].path != "" {
			return a[0].path, true
		}
		return "path", true
	}
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			if a[i].path != "" {
				return a[i].path, true
			}
			return b[i].path, true
		}
	}
	if len(b) > n && b[n].path != "" {
		return b[n].path, true
	}
	if len(a) > n && a[n].path != "" {
		return a[n].path, true
	}
	return "path", true
}

func decodeSnaps(p []byte) ([]snap, error) {
	if len(p) < 5 || p[0] != 1 {
		return nil, errors.New("bad target fingerprint")
	}
	n := binary.BigEndian.Uint32(p[1:5])
	p = p[5:]
	out := make([]snap, 0, n)
	for range n {
		var s snap
		var ok bool
		if s.path, p, ok = getStr(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if len(p) < 1 {
			return nil, errors.New("bad target fingerprint")
		}
		s.exists = p[0] == 1
		p = p[1:]
		if s.kind, p, ok = getStr(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if s.dev, p, ok = getU64(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if s.ino, p, ok = getU64(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if s.vol, p, ok = getU32(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if s.idxHi, p, ok = getU32(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if s.idxLo, p, ok = getU32(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		if len(p) < 1 {
			return nil, errors.New("bad target fingerprint")
		}
		s.hasMeta = p[0] == 1
		p = p[1:]
		var u uint64
		if u, p, ok = getU64(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		s.size = int64(u)
		if u, p, ok = getU64(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		s.mtime = int64(u)
		if s.link, p, ok = getStr(p); !ok {
			return nil, errors.New("bad target fingerprint")
		}
		out = append(out, s)
	}
	if len(p) != 0 {
		return nil, errors.New("bad target fingerprint")
	}
	return out, nil
}

func putU32(b *bytes.Buffer, v uint32) {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], v)
	b.Write(buf[:])
}

func putU64(b *bytes.Buffer, v uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	b.Write(buf[:])
}

func putStr(b *bytes.Buffer, s string) {
	putU32(b, uint32(len(s)))
	b.WriteString(s)
}

func getU32(p []byte) (uint32, []byte, bool) {
	if len(p) < 4 {
		return 0, p, false
	}
	return binary.BigEndian.Uint32(p[:4]), p[4:], true
}

func getU64(p []byte) (uint64, []byte, bool) {
	if len(p) < 8 {
		return 0, p, false
	}
	return binary.BigEndian.Uint64(p[:8]), p[8:], true
}

func getStr(p []byte) (string, []byte, bool) {
	n, rest, ok := getU32(p)
	if !ok || uint32(len(rest)) < n {
		return "", p, false
	}
	return string(rest[:n]), rest[n:], true
}
