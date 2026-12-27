package tools

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSearchResume(t *testing.T) {
	root := cursorTree(t)
	fixed := time.Unix(100, 0)
	if err := filepath.Walk(root, func(path string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(path, fixed, fixed)
	}); err != nil {
		t.Fatal(err)
	}
	d := searchDeps()
	ctx := context.Background()
	_, all, err := d.searchFind(ctx, nil, SearchFindInput{Path: root})
	if err != nil || len(all.Paths) < 3 {
		t.Fatal(err)
	}
	for _, order := range []string{"path", "mtime"} {
		in := SearchFindInput{Path: root, Sort: order, MaxResults: 2}
		var paths []string
		for range len(all.Paths) {
			_, r, err := d.searchFind(ctx, nil, in)
			if err != nil || r.CursorWarning != "" {
				t.Fatal(err, r)
			}
			paths = append(paths, r.Paths...)
			if !r.Truncated {
				break
			}
			if r.PageLimitReason != "items" || r.NextOffset != len(paths) || r.NextCursor == "" {
				t.Fatal(r)
			}
			in.Cursor = r.NextCursor
		}
		if !slices.Equal(paths, all.Paths) {
			t.Fatal(paths, all.Paths)
		}
		in.Offset = 1
		if _, _, err = d.searchFind(ctx, nil, in); err == nil {
			t.Fatal("offset with cursor")
		}
		in.Cursor = ""
		in.Offset = math.MaxInt
		if _, r, e := d.searchFind(ctx, nil, in); e != nil || len(r.Paths) != 0 {
			t.Fatal(r, e)
		}
	}
	in := SearchFindInput{Path: root, Type: "file", MaxResults: 1}
	_, first, _ := d.searchFind(ctx, nil, in)
	in.Cursor = first.NextCursor
	if err := os.Remove(first.Paths[0]); err != nil {
		t.Fatal(err)
	}
	_, second, err := d.searchFind(ctx, nil, in)
	if err != nil || second.CursorWarning != "position_changed" || len(second.Paths) != 1 {
		t.Fatal(second, err)
	}
	in.Pattern = "*.go"
	if _, _, err = d.searchFind(ctx, nil, in); err == nil {
		t.Fatal("changed query")
	}
	if _, _, err = d.fsManifest(ctx, nil, FsManifestInput{Path: root, Cursor: in.Cursor}); err == nil {
		t.Fatal("wrong tool")
	}
}

func TestManifestResume(t *testing.T) {
	root := cursorTree(t)
	d := searchDeps()
	in := FsManifestInput{Path: root, MaxFiles: 1}
	for i := 0; i < 40; i++ {
		_, r, e := d.fsManifest(t.Context(), nil, in)
		off := in
		off.Cursor = ""
		off.Offset = i
		_, expected, err := d.fsManifest(t.Context(), nil, off)
		if e != nil || err != nil || !slices.Equal(r.Dirs, expected.Dirs) || !slices.Equal(r.Files, expected.Files) || r.CursorWarning != "" || r.NextOffset != expected.NextOffset {
			t.Fatal(i, r, e, err)
		}
		if !r.Truncated {
			return
		}
		if r.NextCursor == "" {
			t.Fatal("missing cursor")
		}
		in.Cursor = r.NextCursor
	}
	t.Fatal("cursor did not advance")
}

func BenchmarkPageWalk(b *testing.B) {
	root := b.TempDir()
	for n := range 32 {
		dir := filepath.Join(root, fmt.Sprintf("%02d", n))
		if e := os.Mkdir(dir, 0700); e != nil {
			b.Fatal(e)
		}
		for m := range 32 {
			path := filepath.Join(dir, fmt.Sprintf("%02d", m))
			if e := os.WriteFile(path, []byte("row"), 0600); e != nil {
				b.Fatal(e)
			}
			tm := time.Unix(int64(m), 0)
			if e := os.Chtimes(path, tm, tm); e != nil {
				b.Fatal(e)
			}
		}
	}
	for _, order := range []string{"path", "mtime", "manifest"} {
		for _, off := range []int{0, 32, 960} {
			for _, cursor := range []bool{false, true} {
				if cursor && off == 0 {
					continue
				}
				b.Run(fmt.Sprintf("%s/offset%d/cursor%t", order, off, cursor), func(b *testing.B) {
					d := searchDeps()
					d.Cfg.MaxOutputBytes = -1
					count := 0
					d.visitEntry = func() { count++ }
					run := func(offset, n int, token string) string {
						if order == "manifest" {
							_, o, e := d.fsManifest(b.Context(), nil, FsManifestInput{Path: root, MaxFiles: n, Offset: offset, Cursor: token})
							if e != nil {
								b.Fatal(e)
							}
							return o.NextCursor
						}
						_, o, e := d.searchFind(b.Context(), nil, SearchFindInput{Path: root, MaxResults: n, Sort: order, Offset: offset, Cursor: token})
						if e != nil {
							b.Fatal(e)
						}
						return o.NextCursor
					}
					offset, token := off, ""
					if cursor {
						token = run(0, off, "")
						offset = 0
						if token == "" {
							b.Fatal("no cursor")
						}
					}
					count = 0
					b.ReportAllocs()
					b.ResetTimer()
					for b.Loop() {
						run(offset, 16, token)
					}
					b.ReportMetric(float64(count)/float64(b.N), "entries/op")
				})
			}
		}
	}
}

func TestBestMatches(t *testing.T) {
	var all bestMatches
	for i := range 401 {
		all = append(all, found{key: pageKey{Path: fmt.Sprintf("d/%04d", i), Mtime: time.Unix(int64((i*31)%17), 0)}})
	}
	expected := slices.Clone(all)
	slices.SortStableFunc(expected, func(a, b found) int { return b.key.Mtime.Compare(a.key.Mtime) })
	for _, off := range []int{0, 197, 390, 401} {
		for _, useCursor := range []bool{false, true} {
			var kept bestMatches
			limit := off + 13
			if useCursor {
				limit = 13
			}
			for _, f := range all {
				if useCursor && off > 0 && !expected[off-1].key.before(f.key) {
					continue
				}
				kept.consider(f, limit)
				if len(kept) > limit {
					t.Fatal(len(kept))
				}
			}
			slices.SortFunc(kept, func(a, b found) int { return a.key.compare(b.key) })
			if !useCursor {
				kept = kept[off:]
			}
			if !slices.Equal(kept, expected[off:min(off+13, len(all))]) {
				t.Fatal(off, useCursor)
			}
		}
	}
}

func TestPageResumeChanges(t *testing.T) {
	d := searchDeps()
	in := SearchFindInput{Path: cursorTree(t), Type: "file", Sort: "mtime", MaxResults: 1, Exclude: []string{"c.txt"}}
	_, first, err := d.searchFind(t.Context(), nil, in)
	if err != nil || first.NextCursor == "" {
		t.Fatal(err)
	}
	if err := os.Chtimes(first.Paths[0], time.Unix(5, 0), time.Unix(5, 0)); err != nil {
		t.Fatal(err)
	}
	in.Cursor = first.NextCursor
	in.MaxResults = 3
	if _, r, e := d.searchFind(t.Context(), nil, in); e != nil || r.CursorWarning != "position_changed" {
		t.Fatal(e, r)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, e := d.searchFind(ctx, nil, in); e == nil {
		t.Fatal("ignored cancellation")
	}
	in.Cursor += "!"
	if _, _, e := d.searchFind(t.Context(), nil, in); e == nil {
		t.Fatal("accepted damaged cursor")
	}
}
