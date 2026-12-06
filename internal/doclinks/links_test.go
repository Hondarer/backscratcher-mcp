package doclinks

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode"
)

// link is one inline link or image found outside code.
type link struct {
	line   int
	text   string
	target string
}

// doc is what the check needs from one Markdown file.
type doc struct {
	links    []link
	anchors  map[string]bool
	problems []problem // syntax the check does not support, or an unclosed fence
}

type problem struct {
	line int
	msg  string
}

var (
	atxHeading   = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*))?$`)
	closingHash  = regexp.MustCompile(`[ \t]+#+[ \t]*$`)
	onlyHashes   = regexp.MustCompile(`^#+$`)
	refDef       = regexp.MustCompile(`^ {0,3}\[[^\]]+\]:[ \t]*\S`)
	htmlAnchor   = regexp.MustCompile(`(?i)<a\s[^>]*href\s*=`)
	schemePrefix = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
)

// parse reads a Markdown file: front matter, HTML comments and fenced code blocks are skipped; code
// spans are skipped inside a line. Headings give anchors with GitHub's rule.
func parse(content string) doc {
	d := doc{anchors: map[string]bool{}}
	seen := map[string]int{}
	sc := bufio.NewScanner(strings.NewReader(content))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	n := 0
	inFront := false
	inComment := false
	fence := ""
	fenceLine := 0
	for sc.Scan() {
		n++
		line := strings.TrimSuffix(sc.Text(), "\r")
		if n == 1 && line == "---" {
			inFront = true
			continue
		}
		if inFront {
			if line == "---" {
				inFront = false
			}
			continue
		}
		if fence != "" {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if inComment {
			i := strings.Index(line, "-->")
			if i < 0 {
				continue
			}
			inComment = false
			line = line[i+3:]
		}
		// HTML comments that start on this line (one or more, possibly left open).
		for {
			i := strings.Index(line, "<!--")
			if i < 0 {
				break
			}
			j := strings.Index(line[i+4:], "-->")
			if j < 0 {
				line = line[:i]
				inComment = true
				break
			}
			line = line[:i] + line[i+4+j+3:]
		}
		if f := fenceOpen(line); f != "" {
			fence = f
			fenceLine = n
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil {
			text := strings.TrimSpace(closingHash.ReplaceAllString(" "+m[2], ""))
			if onlyHashes.MatchString(text) {
				text = ""
			}
			if strings.Contains(text, "](") || strings.Contains(text, "<") {
				d.problems = append(d.problems, problem{n, "unsupported heading markup"})
			}
			// Duplicates get -1, -2, ... as github-slugger numbers them.
			base := Slug(text)
			a := base
			for {
				if _, ok := seen[a]; !ok {
					break
				}
				seen[base]++
				a = fmt.Sprintf("%s-%d", base, seen[base])
			}
			seen[a] = 0
			d.anchors[a] = true
		}
		plain := stripCodeSpans(line)
		if refDef.MatchString(plain) || htmlAnchor.MatchString(plain) {
			d.problems = append(d.problems, problem{n, "unsupported link syntax"})
		}
		for _, l := range extractLinks(line) {
			l.line = n
			d.links = append(d.links, l)
		}
	}
	if fence != "" {
		d.problems = append(d.problems, problem{fenceLine, "unclosed code fence"})
	}
	return d
}

// fenceOpen returns the fence string (``` or ~~~ of the opening length) when the line opens a fenced
// code block. Leading spaces of any width are allowed, since fences appear inside list items.
func fenceOpen(line string) string {
	t := strings.TrimLeft(line, " \t")
	for _, c := range []string{"`", "~"} {
		k := 0
		for k < len(t) && t[k] == c[0] {
			k++
		}
		if k >= 3 {
			if c == "`" && strings.Contains(t[k:], "`") {
				return ""
			}
			return t[:k]
		}
	}
	return ""
}

// stripCodeSpans removes code spans (N backticks up to the next run of exactly N backticks) and
// replaces backslash-escaped characters, so that link syntax inside them is not seen.
func stripCodeSpans(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) {
			b.WriteString("  ")
			i += 2
			continue
		}
		if s[i] == '`' {
			k := i
			for k < len(s) && s[k] == '`' {
				k++
			}
			run := k - i
			end := -1
			for j := k; j < len(s); {
				if s[j] != '`' {
					j++
					continue
				}
				m := j
				for m < len(s) && s[m] == '`' {
					m++
				}
				if m-j == run {
					end = m
					break
				}
				j = m
			}
			if end < 0 {
				b.WriteString(s[i:k])
				i = k
				continue
			}
			b.WriteString(strings.Repeat(" ", end-i))
			i = end
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// extractLinks finds [text](target) and ![alt](target) outside code spans.
func extractLinks(line string) []link {
	plain := stripCodeSpans(line)
	var out []link
	for i := 0; i < len(plain); i++ {
		if plain[i] != '[' {
			continue
		}
		// Find the matching ] with nesting.
		depth := 0
		j := i
		for ; j < len(plain); j++ {
			if plain[j] == '[' {
				depth++
			} else if plain[j] == ']' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(plain)-1 || plain[j+1] != '(' {
			continue
		}
		k := j + 2
		var target string
		end := -1
		if k < len(plain) && plain[k] == '<' {
			e := strings.IndexByte(plain[k:], '>')
			if e < 0 {
				continue
			}
			target = plain[k+1 : k+e]
			k += e + 1
		} else {
			p := 0
			s := k
			for ; k < len(plain); k++ {
				c := plain[k]
				if c == ' ' || c == '\t' {
					break
				}
				if c == '(' {
					p++
				} else if c == ')' {
					if p == 0 {
						break
					}
					p--
				}
			}
			target = plain[s:k]
		}
		// Optional title, then ).
		rest := plain[k:]
		trim := strings.TrimLeft(rest, " \t")
		if strings.HasPrefix(trim, ")") {
			end = k + (len(rest) - len(trim)) + 1
		} else if len(trim) > 0 && len(trim) < len(rest) && strings.ContainsRune(`"'(`, rune(trim[0])) {
			closer := map[byte]byte{'"': '"', '\'': '\'', '(': ')'}[trim[0]]
			e := strings.IndexByte(trim[1:], closer)
			if e >= 0 && strings.HasPrefix(strings.TrimLeft(trim[e+2:], " \t"), ")") {
				after := strings.TrimLeft(trim[e+2:], " \t")
				end = len(plain) - len(after) + 1
			}
		}
		if end < 0 {
			continue
		}
		out = append(out, link{text: line[i+1 : j], target: target})
		i = end - 1
	}
	return out
}

// Slug returns the GitHub anchor of a heading text (without the user-content- prefix and without the
// number added to duplicates).
func Slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		case unicode.IsLetter(r) || unicode.Is(unicode.M, r) || unicode.Is(unicode.Nd, r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Pc, r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// repoRoot returns the repository root, two levels above this package.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.Contains(string(b), "module github.com/hondarer/backscratcher-mcp") {
		t.Fatalf("repository root not found at %s", root)
	}
	return root
}

// documents lists the checked files as slash-separated paths relative to root.
func documents(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	for _, f := range []string{"README.md", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(root, f)); err == nil {
			out = append(out, f)
		}
	}
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			r, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(r))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	skills, _ := filepath.Glob(filepath.Join(root, ".agents", "skills", "*", "SKILL.md"))
	for _, s := range skills {
		r, _ := filepath.Rel(root, s)
		out = append(out, filepath.ToSlash(r))
	}
	sort.Strings(out)
	return out
}

// exists reports whether the slash path rel (relative to root) exists with exactly this case in every
// element; real is the actual name of the first element that differs only in case.
func exists(root, rel string) (ok bool, isDir bool, real string) {
	dir := root
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		if p == "" || p == "." {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false, false, ""
		}
		found := false
		for _, e := range entries {
			if e.Name() == p {
				found = true
				isDir = e.IsDir()
				break
			}
			if strings.EqualFold(e.Name(), p) {
				real = e.Name()
			}
		}
		if !found {
			return false, false, real
		}
		dir = filepath.Join(dir, p)
		_ = i
	}
	return true, isDir, ""
}

func TestRepositoryLinks(t *testing.T) {
	root := repoRoot(t)
	files := documents(t, root)
	if len(files) == 0 {
		t.Fatal("no documents found")
	}
	cache := map[string]doc{}
	load := func(rel string) doc {
		if d, ok := cache[rel]; ok {
			return d
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		d := parse(string(b))
		cache[rel] = d
		return d
	}
	var fails []string
	add := func(file string, l link, why string) {
		fails = append(fails, fmt.Sprintf("%s:%d: [%s](%s): %s", file, l.line, l.text, l.target, why))
	}
	for _, f := range files {
		d := load(f)
		for _, p := range d.problems {
			fails = append(fails, fmt.Sprintf("%s:%d: %s", f, p.line, p.msg))
		}
		for _, l := range d.links {
			target := l.target
			if target == "" {
				add(f, l, "empty link")
				continue
			}
			if schemePrefix.MatchString(target) || strings.HasPrefix(target, "//") {
				continue
			}
			pth, frag, _ := strings.Cut(target, "#")
			if frag != "" {
				if u, err := url.PathUnescape(frag); err == nil {
					frag = u
				}
			}
			if pth == "" {
				if !d.anchors[frag] {
					add(f, l, "no heading for #"+frag)
				}
				continue
			}
			if u, err := url.PathUnescape(pth); err == nil {
				pth = u
			}
			var rel string
			if strings.HasPrefix(pth, "/") {
				rel = path.Clean(strings.TrimPrefix(pth, "/"))
			} else {
				rel = path.Clean(path.Join(path.Dir(f), pth))
			}
			if rel == ".." || strings.HasPrefix(rel, "../") {
				add(f, l, "outside the repository")
				continue
			}
			ok, isDir, real := exists(root, rel)
			if !ok {
				if real != "" {
					add(f, l, "no such file (case differs: "+real+")")
				} else {
					add(f, l, "no such file")
				}
				continue
			}
			if frag == "" {
				continue
			}
			if isDir {
				add(f, l, "anchor on a directory")
				continue
			}
			if strings.HasSuffix(rel, ".md") && !load(rel).anchors[frag] {
				add(f, l, "no heading for #"+frag)
			}
		}
	}
	for _, s := range fails {
		t.Error(s)
	}
	if len(fails) > 0 {
		t.Errorf("%d broken links in %d documents", len(fails), len(files))
	}
}
