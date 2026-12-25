package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/tools"
)

// The reference (tools.md, reference.md and client.md) is the source of the tool list and the option
// tables. These tests compare them with the names the code registers, and check that the other documents
// only use names the reference has.

var (
	// Names in the first cell of a table row: `--name` in backticks, or a (linked) `tool_name`.
	optionCell = regexp.MustCompile("`(--[a-z][a-z0-9-]*)`")
	toolCell   = regexp.MustCompile("^\\[?`([a-z][a-z0-9]*_[a-z0-9_]+)`")
	// Names anywhere in a text, in backticks.
	optionMention = regexp.MustCompile("`(--[a-z][a-z0-9-]*)[`= ]")
	toolMention   = regexp.MustCompile("`([a-z][a-z0-9]*_[a-z0-9_]+)`")
)

// toolPrefixes are the first words of the tool names; a backticked word with another first word is not
// taken as a tool name.
var toolPrefixes = []string{"help", "exec", "env", "job", "fs", "search", "archive", "sys", "net", "proc", "svc", "log", "disk", "reg", "transfer", "proxy", "forward", "data", "sqlite", "container", "sched", "batch", "dns"}

// externalOptions are options of other programs (ssh, claude, copilot, code-server, curl, podman) and of
// the skills' own scripts; the reference does not describe them.
var externalOptions = map[string]bool{
	"--allow-all-tools": true, "--batch": true, "--commit": true, "--dangerously-skip-permissions": true,
	"--extension": true, "--install-extension": true, "--locale": true, "--model": true, "--network": true,
	"--no-mouse": true, "--persistent": true, "--prune": true, "--purge": true, "--reconnection-grace-time": true,
	"--scope": true, "--session-socket": true, "--ssl-revoke-best-effort": true, "--stdin": true,
	"--user-data-dir": true,
	// --read-only is rejected at startup; the operations guide documents the error and its remedy.
	"--read-only": true,
}

// externalNames are names with a tool prefix that are not tools: functions of the skills' shared
// shell helpers (scripts/skill-lib/posix.sh).
var externalNames = map[string]bool{"proc_pids": true}

// mentions reports whether text has name as a whole word (--proxy is not found in --proxy-allow-host).
func mentions(text, name string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], name)
		if j < 0 {
			return false
		}
		end := i + j + len(name)
		if end == len(text) || !strings.ContainsRune("abcdefghijklmnopqrstuvwxyz0123456789_-", rune(text[end])) {
			return true
		}
		i = end
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// tableAfter returns the rows of the first table after the first line equal to heading (or from the
// start when heading is empty) whose header row starts with a cell in headers.
func tableAfter(t *testing.T, file, text, heading string, headers ...string) []string {
	t.Helper()
	lines := strings.Split(text, "\n")
	i := 0
	if heading != "" {
		for i < len(lines) && lines[i] != heading {
			i++
		}
		if i == len(lines) {
			t.Fatalf("%s: heading %q not found", file, heading)
		}
	}
	for ; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "|") {
			continue
		}
		first := strings.TrimSpace(strings.Split(lines[i], "|")[1])
		match := false
		for _, h := range headers {
			match = match || first == h
		}
		if !match {
			continue
		}
		var rows []string
		for j := i + 2; j < len(lines) && strings.HasPrefix(lines[j], "|"); j++ {
			rows = append(rows, lines[j])
		}
		if len(rows) == 0 {
			t.Fatalf("%s: the table under %q has no rows", file, heading)
		}
		return rows
	}
	t.Fatalf("%s: no table with header %v after %q", file, headers, heading)
	return nil
}

// cell returns the n-th cell (0-based) of a table row.
func cell(row string, n int) string {
	cells := strings.Split(row, "|")
	if n+1 >= len(cells) {
		return ""
	}
	return strings.TrimSpace(cells[n+1])
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// compare fails with the names the document lacks and the names it has in excess.
func compare(t *testing.T, what, file string, code, doc map[string]bool) {
	t.Helper()
	var missing, extra []string
	for _, k := range sortedKeys(code) {
		if !doc[k] {
			missing = append(missing, k)
		}
	}
	for _, k := range sortedKeys(doc) {
		if !code[k] {
			extra = append(extra, k)
		}
	}
	if len(missing) > 0 || len(extra) > 0 {
		t.Errorf("%s in %s does not match the code\n  missing from the document: %v\n  in the document but not in the code: %v", what, file, missing, extra)
	}
}

func codeTools(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for name := range tools.Catalog() {
		names[name] = true
	}
	bridgeTools, err := bridge.ToolNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range bridgeTools {
		names[name] = true
	}
	return names
}

func targetFlags(t *testing.T) map[string]bool {
	t.Helper()
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if _, _, err := parseFlags(fs, []string{"--mcp"}); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) { names["--"+f.Name] = true })
	return names
}

func bridgeFlags(t *testing.T) map[string]bool {
	t.Helper()
	fs := flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var opt bridge.Options
	opt.AddFlags(fs)
	names := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) { names["--"+f.Name] = true })
	// bridge and session start register --profile themselves and expand it before parsing.
	names["--profile"] = true
	return names
}

func namesIn(rows []string, re *regexp.Regexp) map[string]bool {
	names := map[string]bool{}
	for _, row := range rows {
		for _, m := range re.FindAllStringSubmatch(cell(row, 0), -1) {
			names[m[1]] = true
		}
	}
	return names
}

// toolListNames returns the tool names of the tool list of tools.md; the tool is the second cell.
func toolListNames(t *testing.T, file, text, heading string, header string) map[string]bool {
	t.Helper()
	rows := tableAfter(t, file, text, heading, header)
	names := map[string]bool{}
	for _, row := range rows {
		if m := toolCell.FindStringSubmatch(cell(row, 1)); m != nil {
			names[m[1]] = true
		}
	}
	return names
}

type language struct {
	dir          string
	toolsHeading string
	toolsHeader  string
	optHeading   string
	optHeader    string
}

var languages = []language{
	{"ja", "## ツール一覧", "分類", "### オプション", "オプション"},
	{"en", "## Tool list", "Category", "### Options", "Option"},
}

func TestReferenceToolList(t *testing.T) {
	root := repoRoot(t)
	code := codeTools(t)
	for _, l := range languages {
		file := filepath.Join(root, "docs", l.dir, "tools.md")
		doc := toolListNames(t, file, readText(t, file), l.toolsHeading, l.toolsHeader)
		compare(t, "the tool list", filepath.ToSlash(filepath.Join("docs", l.dir, "tools.md")), code, doc)
	}
}

func TestReferenceOptionTables(t *testing.T) {
	root := repoRoot(t)
	target, bridgeOpts := targetFlags(t), bridgeFlags(t)
	for _, l := range languages {
		ref := filepath.Join(root, "docs", l.dir, "reference.md")
		rows := tableAfter(t, ref, readText(t, ref), l.optHeading, l.optHeader)
		compare(t, "the options table (--mcp)", filepath.ToSlash(filepath.Join("docs", l.dir, "reference.md")), target, namesIn(rows, optionCell))

		client := filepath.Join(root, "docs", l.dir, "client.md")
		rows = tableAfter(t, client, readText(t, client), "", l.optHeader)
		compare(t, "the options table (bridge)", filepath.ToSlash(filepath.Join("docs", l.dir, "client.md")), bridgeOpts, namesIn(rows, optionCell))
	}
}

// otherDocs lists the documents that mention tools and options but are not the reference.
func otherDocs(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	for _, pattern := range []string{
		"README.md",
		"docs/README.md",
		"docs/*/*.md",
		".agents/skills/*/SKILL.md",
		"internal/tools/help/*.md",
	} {
		m, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	return files
}

// Every tool and option named in another document is one the reference describes.
func TestDocumentsUseReferenceNames(t *testing.T) {
	root := repoRoot(t)
	referenceText := map[string]string{}
	for _, l := range languages {
		var all string
		for _, name := range []string{"reference.md", "tools.md", "client.md"} {
			all += readText(t, filepath.Join(root, "docs", l.dir, name)) + "\n"
		}
		referenceText[l.dir] = all
	}
	prefix := map[string]bool{}
	for _, p := range toolPrefixes {
		prefix[p] = true
	}
	for _, file := range otherDocs(t, root) {
		rel, _ := filepath.Rel(root, file)
		rel = filepath.ToSlash(rel)
		text := readText(t, file)
		// The reference a document is checked against: its own language, else the Japanese one.
		ref := referenceText["ja"]
		if strings.HasPrefix(rel, "docs/en/") {
			ref = referenceText["en"]
		}
		inReference := func(name string) bool { return mentions(ref, name) }
		var unknown []string
		seen := map[string]bool{}
		report := func(name string) {
			if !seen[name] {
				seen[name] = true
				unknown = append(unknown, name)
			}
		}
		inFence := false
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
			}
			if inFence {
				continue
			}
			for _, m := range toolMention.FindAllStringSubmatch(line, -1) {
				name := m[1]
				first, _, _ := strings.Cut(name, "_")
				if prefix[first] && !externalNames[name] && !mentions(ref, name) {
					report(name)
				}
			}
			for _, m := range optionMention.FindAllStringSubmatch(line+" ", -1) {
				if !externalOptions[m[1]] && !inReference(m[1]) {
					report(m[1])
				}
			}
		}
		if len(unknown) > 0 {
			t.Errorf("%s names tools or options the reference does not have: %v", rel, unknown)
		}
	}
}
