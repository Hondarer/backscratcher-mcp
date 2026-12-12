package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

func TestGrepFileContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	os.WriteFile(path, []byte("a\nhit1\nb\nc\nhit2\nhit3\nd\ne\n"), 0o644)
	var got []Match
	opt := grepOptions{re: regexp.MustCompile("hit"), ch: textenc.Choice{Enc: textenc.UTF8}, before: 1, after: 1}
	if err := grepFile(path, opt, func(m Match) grepAction { got = append(got, m); return grepContinue }); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		line          int
		before, after []string
	}{
		{2, []string{"a"}, []string{"b"}},
		{5, []string{"c"}, []string{"hit3"}}, // a following match also serves as trailing context
		{6, []string{"hit2"}, []string{"d"}},
	}
	if len(got) != len(want) {
		t.Fatalf("matches = %+v", got)
	}
	for i, w := range want {
		if got[i].Line != w.line || !slices.Equal(got[i].Before, w.before) || !slices.Equal(got[i].After, w.after) {
			t.Errorf("match %d = %+v, want line %d before %q after %q", i, got[i], w.line, w.before, w.after)
		}
	}

	// Without context, grepNextFile stops after the first match.
	got = nil
	opt.before, opt.after = 0, 0
	grepFile(path, opt, func(m Match) grepAction { got = append(got, m); return grepNextFile })
	if len(got) != 1 || got[0].Line != 2 {
		t.Errorf("first match only: %+v", got)
	}
}

func searchDeps() *Deps {
	cfg := config.Default()
	cfg.LogFile = ""
	return &Deps{Cfg: cfg}
}

func writeRelFiles(t *testing.T, root string, rels []string) {
	t.Helper()
	for _, rel := range rels {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("hit\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func relSet(t *testing.T, root string, paths []string) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	for _, p := range paths {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		got[filepath.ToSlash(rel)] = true
	}
	return got
}

func assertPresent(t *testing.T, got map[string]bool, present, absent []string) {
	t.Helper()
	var have []string
	for k := range got {
		have = append(have, k)
	}
	slices.Sort(have)
	for _, p := range present {
		if !got[p] {
			t.Errorf("missing %s (have %s)", p, strings.Join(have, ", "))
		}
	}
	for _, p := range absent {
		if got[p] {
			t.Errorf("unexpected %s", p)
		}
	}
}

// listedPaths runs one search tool and returns slash-separated paths relative to root.
// dirs == nil omits exclude_dirs; a non-nil slice, including empty, is passed through.
func listedPaths(t *testing.T, d *Deps, tool, root string, dirs []string, gitignore bool) map[string]bool {
	t.Helper()
	ctx := context.Background()
	switch tool {
	case "search_grep":
		_, out, err := d.searchGrep(ctx, nil, SearchGrepInput{
			Pattern: "hit", Path: root, OutputMode: "files", ExcludeDirs: dirs, Gitignore: &gitignore,
		})
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, f := range out.Files {
			paths = append(paths, f.Path)
		}
		return relSet(t, root, paths)
	case "search_find":
		_, out, err := d.searchFind(ctx, nil, SearchFindInput{
			Path: root, Type: "file", ExcludeDirs: dirs, Gitignore: &gitignore,
		})
		if err != nil {
			t.Fatal(err)
		}
		return relSet(t, root, out.Paths)
	case "fs_manifest":
		_, out, err := d.fsManifest(ctx, nil, FsManifestInput{Path: root, ExcludeDirs: dirs})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, f := range out.Files {
			got[f.Path] = true
		}
		return got
	default:
		t.Fatalf("unknown tool %s", tool)
		return nil
	}
}

func TestExcludeDirs(t *testing.T) {
	root := t.TempDir()
	writeRelFiles(t, root, []string{
		"keep.txt",
		".git/HEAD",
		".git/hooks/pre-commit",
		".git/hooks/.git/no.txt",
		".git/.svn/hidden.txt",
		".git/node_modules/x.txt",
		".hg/h.txt",
		".svn/s.txt",
		"node_modules/n.js",
		"node_modules/.git/inner.txt",
	})
	d := searchDeps()
	topPresent := []string{"keep.txt", "node_modules/n.js"}
	topVCS := []string{".git/HEAD", ".hg/h.txt", ".svn/s.txt", "node_modules/.git/inner.txt"}

	for _, tool := range []string{"search_grep", "search_find", "fs_manifest"} {
		t.Run(tool, func(t *testing.T) {
			t.Run("omit", func(t *testing.T) {
				got := listedPaths(t, d, tool, root, nil, false)
				assertPresent(t, got, topPresent, topVCS)
			})
			t.Run("add", func(t *testing.T) {
				got := listedPaths(t, d, tool, root, []string{"node_modules"}, false)
				assertPresent(t, got, []string{"keep.txt"}, append(append([]string{}, topVCS...), "node_modules/n.js"))
			})
			t.Run("empty", func(t *testing.T) {
				got := listedPaths(t, d, tool, root, []string{}, false)
				assertPresent(t, got, append(append([]string{}, topPresent...), topVCS...), nil)
			})
			t.Run("root", func(t *testing.T) {
				git := filepath.Join(root, ".git")
				got := listedPaths(t, d, tool, git, nil, false)
				assertPresent(t, got,
					[]string{"HEAD", "hooks/pre-commit", "node_modules/x.txt"},
					[]string{"hooks/.git/no.txt", ".svn/hidden.txt"},
				)
				got = listedPaths(t, d, tool, git, []string{"node_modules"}, false)
				assertPresent(t, got,
					[]string{"HEAD", "hooks/pre-commit"},
					[]string{"hooks/.git/no.txt", ".svn/hidden.txt", "node_modules/x.txt"},
				)
				got = listedPaths(t, d, tool, git, []string{}, false)
				assertPresent(t, got, []string{
					"HEAD", "hooks/pre-commit", "hooks/.git/no.txt", ".svn/hidden.txt", "node_modules/x.txt",
				}, nil)
				hooks := filepath.Join(git, "hooks")
				got = listedPaths(t, d, tool, hooks, nil, false)
				assertPresent(t, got, []string{"pre-commit"}, []string{".git/no.txt"})
			})
		})
	}
}

func TestExcludeDirsJSONShape(t *testing.T) {
	var omitted SearchGrepInput
	if err := json.Unmarshal([]byte(`{}`), &omitted); err != nil {
		t.Fatal(err)
	}
	if omitted.ExcludeDirs != nil {
		t.Fatalf("omitted exclude_dirs = %#v", omitted.ExcludeDirs)
	}
	var empty SearchGrepInput
	if err := json.Unmarshal([]byte(`{"exclude_dirs":[]}`), &empty); err != nil {
		t.Fatal(err)
	}
	if empty.ExcludeDirs == nil || len(empty.ExcludeDirs) != 0 {
		t.Fatalf("empty exclude_dirs = %#v", empty.ExcludeDirs)
	}
	var named SearchFindInput
	if err := json.Unmarshal([]byte(`{"exclude_dirs":["node_modules"],"details":false}`), &named); err != nil {
		t.Fatal(err)
	}
	if named.Details || len(named.ExcludeDirs) != 1 || named.ExcludeDirs[0] != "node_modules" {
		t.Fatalf("named = %+v", named)
	}
	var manifest FsManifestInput
	if err := json.Unmarshal([]byte(`{"exclude_dirs":[]}`), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.ExcludeDirs == nil {
		t.Fatal("fs_manifest empty exclude_dirs decoded as nil")
	}
}

func TestExcludeGlob(t *testing.T) {
	root := t.TempDir()
	writeRelFiles(t, root, []string{
		"a.js", "a.min.js", "sub/b.min.js", "sub/c.js",
		"vendor/x.js", "vendor/nested/y.js", "src/vendor/z.js",
		"src/gen/out.go", "src/gen/nested/z.go", "src/gen2/ok.go", "src/keep.go", "keep.txt",
	})
	d := searchDeps()
	off := false
	ctx := context.Background()

	grep := func(in SearchGrepInput) map[string]bool {
		t.Helper()
		in.Pattern = "hit"
		in.Path = cmpOr(in.Path, root)
		in.OutputMode = "files"
		in.Gitignore = &off
		_, out, err := d.searchGrep(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, f := range out.Files {
			paths = append(paths, f.Path)
		}
		return relSet(t, in.Path, paths)
	}
	find := func(in SearchFindInput) map[string]bool {
		t.Helper()
		in.Path = cmpOr(in.Path, root)
		in.Gitignore = &off
		_, out, err := d.searchFind(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		return relSet(t, in.Path, out.Paths)
	}

	t.Run("basename", func(t *testing.T) {
		absent := []string{"a.min.js", "sub/b.min.js"}
		present := []string{"a.js", "sub/c.js", "keep.txt"}
		assertPresent(t, grep(SearchGrepInput{Exclude: []string{"*.min.js"}}), present, absent)
		assertPresent(t, find(SearchFindInput{Type: "file", Exclude: []string{"*.min.js"}}), present, absent)
	})
	t.Run("directory", func(t *testing.T) {
		absent := []string{"vendor/x.js", "vendor/nested/y.js", "src/vendor/z.js", "vendor"}
		present := []string{"keep.txt", "a.js"}
		assertPresent(t, grep(SearchGrepInput{Exclude: []string{"vendor"}}), present, absent[:3])
		got := find(SearchFindInput{Exclude: []string{"vendor"}})
		assertPresent(t, got, present, absent)
	})
	t.Run("relative", func(t *testing.T) {
		absent := []string{"src/gen/out.go", "src/gen/nested/z.go"}
		present := []string{"src/gen2/ok.go", "src/keep.go"}
		assertPresent(t, grep(SearchGrepInput{Exclude: []string{"src/gen/**"}}), present, absent)
		assertPresent(t, find(SearchFindInput{Type: "file", Exclude: []string{"src/gen/**"}}), present, absent)
	})
	t.Run("include and exclude", func(t *testing.T) {
		present := []string{"a.js", "sub/c.js"}
		absent := []string{"a.min.js", "sub/b.min.js", "src/keep.go"}
		assertPresent(t, grep(SearchGrepInput{Include: "*.js", Exclude: []string{"*.min.js"}}), present, absent)
		assertPresent(t, find(SearchFindInput{Pattern: "*.js", Exclude: []string{"*.min.js"}}), present, []string{"a.min.js", "sub/b.min.js", "src/keep.go"})
	})
	t.Run("bad pattern", func(t *testing.T) {
		_, _, err := d.searchGrep(ctx, nil, SearchGrepInput{Pattern: "hit", Path: root, Exclude: []string{"["}})
		if err == nil || !strings.HasPrefix(err.Error(), "exclude:") {
			t.Fatalf("search_grep error = %v", err)
		}
		_, _, err = d.searchFind(ctx, nil, SearchFindInput{Path: root, Exclude: []string{"["}})
		if err == nil || !strings.HasPrefix(err.Error(), "exclude:") {
			t.Fatalf("search_find error = %v", err)
		}
	})
	t.Run("root is kept", func(t *testing.T) {
		vendor := filepath.Join(root, "vendor")
		assertPresent(t, grep(SearchGrepInput{Path: vendor, Exclude: []string{"vendor"}}), []string{"x.js", "nested/y.js"}, nil)
		assertPresent(t, find(SearchFindInput{Path: vendor, Type: "file", Exclude: []string{"vendor"}}), []string{"x.js", "nested/y.js"}, nil)
		_, out, err := d.searchGrep(ctx, nil, SearchGrepInput{
			Pattern: "hit", Path: filepath.Join(root, "a.min.js"), Exclude: []string{"*.min.js"},
			OutputMode: "files", Gitignore: &off,
		})
		if err != nil || len(out.Files) != 1 {
			t.Fatalf("root file: %+v %v", out.Files, err)
		}
	})
}

func cmpOr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func TestSearchFindDetails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.txt", filepath.Join(dir, "link")); err != nil {
		t.Logf("symlink not created: %v", err)
	}
	d := searchDeps()
	off := false
	ctx := context.Background()

	_, list, err := d.fsList(ctx, nil, FsListInput{Path: dir})
	if err != nil {
		t.Fatal(err)
	}
	_, sub, err := d.fsList(ctx, nil, FsListInput{Path: filepath.Join(dir, "sub")})
	if err != nil {
		t.Fatal(err)
	}
	_, find, err := d.searchFind(ctx, nil, SearchFindInput{Path: dir, Details: true, Gitignore: &off})
	if err != nil {
		t.Fatal(err)
	}
	if find.Paths == nil || len(find.Paths) != 0 {
		t.Fatalf("paths = %#v", find.Paths)
	}
	byPath := map[string]FindEntry{}
	for _, e := range find.Entries {
		byPath[e.Path] = e
	}
	check := func(base string, entries []Entry) {
		t.Helper()
		for _, e := range entries {
			p := filepath.Join(base, e.Name)
			got, ok := byPath[p]
			if !ok {
				t.Errorf("missing %s", p)
				continue
			}
			if got.Path != p || got.Type != e.Type || got.Size != e.Size || got.Mode != e.Mode || got.ModTime != e.ModTime {
				t.Errorf("%s\n find %+v\n list %+v", e.Name, got, e)
			}
		}
	}
	check(dir, list.Entries)
	check(filepath.Join(dir, "sub"), sub.Entries)
	if _, ok := byPath[filepath.Join(dir, "sub", "b.txt")]; !ok {
		t.Error("nested file missing from entries")
	}

	for _, details := range []bool{false, true} {
		in := SearchFindInput{Path: dir, Gitignore: &off, Details: details}
		if !details {
			// The omitted and false cases share the zero value. Also check JSON false.
			raw := SearchFindInput{}
			if err := json.Unmarshal([]byte(fmt.Sprintf(`{"path":%q,"details":false}`, dir)), &raw); err != nil {
				t.Fatal(err)
			}
			if raw.Details {
				t.Fatal("details false decoded as true")
			}
		}
		_, out, err := d.searchFind(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if details {
			if !bytes.Contains(body, []byte(`"entries"`)) || !bytes.Contains(body, []byte(`"paths":[]`)) {
				t.Fatalf("details json = %s", body)
			}
		} else if bytes.Contains(body, []byte(`"entries"`)) {
			t.Fatalf("entries present without details: %s", body)
		}
	}

	_, none, err := d.searchFind(ctx, nil, SearchFindInput{Path: dir, Pattern: "no-such-*", Details: true, Gitignore: &off})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(none)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body, []byte(`"entries":[]`)) || !bytes.Contains(body, []byte(`"paths":[]`)) {
		t.Fatalf("empty details json = %s", body)
	}

	page := t.TempDir()
	base := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	for i := range 5 {
		p := filepath.Join(page, fmt.Sprintf("f%d.txt", i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		ts := base.Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(p, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	for _, sort := range []string{"", "mtime"} {
		t.Run("page/"+cmpOr(sort, "path"), func(t *testing.T) {
			plainIn := SearchFindInput{Path: page, Gitignore: &off, Sort: sort, MaxResults: 2, Offset: 1}
			detailIn := plainIn
			detailIn.Details = true
			_, plain, err := d.searchFind(ctx, nil, plainIn)
			if err != nil {
				t.Fatal(err)
			}
			_, detailed, err := d.searchFind(ctx, nil, detailIn)
			if err != nil {
				t.Fatal(err)
			}
			if !plain.Truncated || plain.NextOffset != 3 || detailed.Truncated != plain.Truncated || detailed.NextOffset != plain.NextOffset {
				t.Fatalf("plain trunc=%v off=%d details trunc=%v off=%d", plain.Truncated, plain.NextOffset, detailed.Truncated, detailed.NextOffset)
			}
			if len(detailed.Paths) != 0 || len(detailed.Entries) != len(plain.Paths) {
				t.Fatalf("plain %v details paths %v entries %d", plain.Paths, detailed.Paths, len(detailed.Entries))
			}
			for i, p := range plain.Paths {
				if detailed.Entries[i].Path != p {
					t.Errorf("result %d = %s, want %s", i, detailed.Entries[i].Path, p)
				}
			}
		})
	}

	// A tight output limit stops on entries sooner than on paths.
	one := FindEntry{}
	_, sample, err := d.searchFind(ctx, nil, SearchFindInput{Path: page, Gitignore: &off, Details: true, MaxResults: 1})
	if err != nil || len(sample.Entries) != 1 {
		t.Fatal(err, sample.Entries)
	}
	one = sample.Entries[0]
	pathSize := len(mustJSON(t, one.Path)) + 1
	entrySize := len(mustJSON(t, one)) + 1
	if entrySize <= pathSize {
		t.Fatalf("entry json (%d) is not larger than the path (%d)", entrySize, pathSize)
	}
	tight := searchDeps()
	tight.Cfg.MaxOutputBytes = pathSize * 2
	_, pathsOut, err := tight.searchFind(ctx, nil, SearchFindInput{Path: page, Gitignore: &off})
	if err != nil {
		t.Fatal(err)
	}
	_, entriesOut, err := tight.searchFind(ctx, nil, SearchFindInput{Path: page, Gitignore: &off, Details: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(pathsOut.Paths) < 2 || len(entriesOut.Entries) != 1 || !entriesOut.Truncated {
		t.Fatalf("byte limit paths=%d entries=%d truncated=%v (pathSize=%d entrySize=%d limit=%d)",
			len(pathsOut.Paths), len(entriesOut.Entries), entriesOut.Truncated, pathSize, entrySize, tight.Cfg.MaxOutputBytes)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A link that disappears after the directory scan still consumes one offset position.
func TestManifestUnreadableLink(t *testing.T) {
	pg := newPager(0, 1, -1)
	var out wire.FsManifestOutput
	if err := addManifestLink(pg, &out, filepath.Join(t.TempDir(), "gone"), "gone"); err != nil {
		t.Fatal(err)
	}
	if out.Skipped != 1 || len(out.Links) != 0 || pg.pos != 1 || pg.taken != 0 {
		t.Fatalf("manifest = %+v, pager = %+v", out, pg)
	}
}

func TestManifestLinkOutputLimit(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := strings.Repeat("x", 100)
	if err := os.Symlink(target, filepath.Join(root, "b")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks unavailable: %v", err)
		}
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default()}
	d.Cfg.MaxOutputBytes = 64
	_, out, err := d.fsManifest(t.Context(), nil, FsManifestInput{Path: root})
	if err != nil || !out.Truncated || out.NextOffset != 1 || len(out.Dirs) != 1 || len(out.Links) != 0 {
		t.Fatalf("first page: %+v, %v", out, err)
	}
	_, out, err = d.fsManifest(t.Context(), nil, FsManifestInput{Path: root, Offset: out.NextOffset})
	want := []wire.ManifestLink{{Path: "b", Target: target}}
	if err != nil || out.Truncated || !slices.Equal(out.Links, want) {
		t.Fatalf("second page: %+v, %v", out, err)
	}
}

// Entries that are not regular files, directories or symbolic links are listed in others, and
// count in the pager as links do.
func TestManifestOthers(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.SpecialEntry(t, filepath.Join(root, "a", "special"))
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default()}
	_, out, err := d.fsManifest(t.Context(), nil, FsManifestInput{Path: root})
	if err != nil || !slices.Equal(out.Others, []string{"a/special"}) || len(out.Files) != 1 || !slices.Equal(out.Dirs, []string{"a"}) || len(out.Links) != 0 || out.Skipped != 0 {
		t.Fatalf("manifest: %+v, %v", out, err)
	}
	want := [][]string{{"a"}, {"a/special"}, {"b.txt"}}
	for offset, w := range want {
		_, out, err := d.fsManifest(t.Context(), nil, FsManifestInput{Path: root, MaxFiles: 1, Offset: offset})
		paths := slices.Concat(out.Dirs, out.Others)
		for _, f := range out.Files {
			paths = append(paths, f.Path)
		}
		more := offset+1 < len(want)
		if err != nil || !slices.Equal(paths, w) || out.Truncated != more || (more && out.NextOffset != offset+1) {
			t.Fatalf("offset %d, want %q: %+v, %v", offset, w, out, err)
		}
	}
	_, out, err = d.fsManifest(t.Context(), nil, FsManifestInput{Path: root, Include: "**/*"})
	if err != nil || out.Others == nil || len(out.Others) != 0 {
		t.Errorf("include: %+v, %v", out, err)
	}
}
