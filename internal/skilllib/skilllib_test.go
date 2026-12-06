package skilllib

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

const source = "scripts/skill-lib/posix.sh"

// skills are the skills that carry a copy of the source as scripts/lib/posix.sh.
var skills = []string{
	"backscratcher-code-server",
	"backscratcher-connect",
	"backscratcher-vscode-remote-ssh",
}

// repoRoot returns the repository root, two levels above this package.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repository root not found at %s", root)
	}
	return root
}

func TestCopiesMatchSource(t *testing.T) {
	root := repoRoot(t)
	want, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(source)))
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 {
		t.Fatalf("%s is empty", source)
	}
	for _, s := range skills {
		rel := ".agents/skills/" + s + "/scripts/lib/posix.sh"
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("%s: %v (copy %s to it)", rel, err, source)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from %s; edit the source and copy it", rel, source)
		}
	}
}

// Every posix.sh under the skills must be one of the known copies, so that a new copy is checked.
func TestNoUnlistedCopies(t *testing.T) {
	root := repoRoot(t)
	found, err := filepath.Glob(filepath.Join(root, ".agents", "skills", "*", "scripts", "lib", "posix.sh"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range found {
		r, _ := filepath.Rel(root, f)
		got = append(got, filepath.ToSlash(r))
	}
	var want []string
	for _, s := range skills {
		want = append(want, ".agents/skills/"+s+"/scripts/lib/posix.sh")
	}
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("copies = %v, want %v (add the skill to skills in this test)", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("copies = %v, want %v", got, want)
		}
	}
}
