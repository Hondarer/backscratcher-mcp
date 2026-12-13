//go:build linux

package procfs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseStat(t *testing.T) {
	tests := []struct {
		name   string
		stat   string
		ok     bool
		want   Stat
		fields []string
	}{
		{
			name:   "ordinary",
			stat:   "1234 (bash) S 1 1234 1234 0 -1\n",
			ok:     true,
			want:   Stat{Name: "bash", State: "S", PPID: 1, PGID: 1234, Session: 1234},
			fields: []string{"S", "1", "1234", "1234", "0", "-1"},
		},
		{
			name:   "spaces in comm",
			stat:   "12 (my proc) S 34 56 78 0\n",
			ok:     true,
			want:   Stat{Name: "my proc", State: "S", PPID: 34, PGID: 56, Session: 78},
			fields: []string{"S", "34", "56", "78", "0"},
		},
		{
			name:   "parentheses in comm",
			stat:   "12 (a (b) c) R 1 2 3",
			ok:     true,
			want:   Stat{Name: "a (b) c", State: "R", PPID: 1, PGID: 2, Session: 3},
			fields: []string{"R", "1", "2", "3"},
		},
		{
			name:   "last parenthesis ends comm",
			stat:   "12 (name)) D 4 5 6",
			ok:     true,
			want:   Stat{Name: "name)", State: "D", PPID: 4, PGID: 5, Session: 6},
			fields: []string{"D", "4", "5", "6"},
		},
		{
			name:   "extra spaces",
			stat:   "1 (n)  S   2   3   4\n",
			ok:     true,
			want:   Stat{Name: "n", State: "S", PPID: 2, PGID: 3, Session: 4},
			fields: []string{"S", "2", "3", "4"},
		},
		{
			name:   "non-numeric ids stay zero",
			stat:   "9 (n) Z pp pg se",
			ok:     true,
			want:   Stat{Name: "n", State: "Z"},
			fields: []string{"Z", "pp", "pg", "se"},
		},
		{name: "empty"},
		{name: "no parentheses", stat: "12 name S 1 2 3"},
		{name: "only opening parenthesis", stat: "12 (name S 1 2 3"},
		{name: "close before open", stat: "12 ) (name S 1 2 3"},
		{name: "only comm", stat: "1 (name)"},
		{name: "too few fields", stat: "12 (name) S 1 2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseStat(tc.stat)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}
			if !tc.ok {
				return
			}
			if got.Name != tc.want.Name || got.State != tc.want.State || got.PPID != tc.want.PPID || got.PGID != tc.want.PGID || got.Session != tc.want.Session {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if !slices.Equal(got.Fields, tc.fields) {
				t.Errorf("Fields = %q, want %q", got.Fields, tc.fields)
			}
			if got.State != got.Fields[0] {
				t.Errorf("State = %q, Fields[0] = %q", got.State, got.Fields[0])
			}
		})
	}
}

func TestReadStat(t *testing.T) {
	root := t.TempDir()
	writeStat(t, root, "12", "12 (my proc) S 34 56 78 0\n")
	writeStat(t, root, "7", "not a stat file")
	if err := os.Mkdir(filepath.Join(root, "8"), 0o755); err != nil {
		t.Fatal(err)
	}
	setProcRoot(t, root)

	st, ok := ReadStat(12)
	if !ok || st.Name != "my proc" || st.State != "S" || st.PPID != 34 || st.PGID != 56 || st.Session != 78 {
		t.Fatalf("ReadStat(12) = %+v, %v", st, ok)
	}
	if _, ok := ReadStat(7); ok {
		t.Fatal("ReadStat parsed a file without a comm field")
	}
	if _, ok := ReadStat(8); ok {
		t.Fatal("ReadStat succeeded without a stat file")
	}
	if _, ok := ReadStat(99); ok {
		t.Fatal("ReadStat succeeded for a missing pid")
	}
	if _, ok := ReadStat(0); ok {
		t.Fatal("ReadStat succeeded for pid 0")
	}
	if _, ok := ReadStat(-1); ok {
		t.Fatal("ReadStat succeeded for a negative pid")
	}
}

func TestReadStatSelf(t *testing.T) {
	pid := os.Getpid()
	st, ok := ReadStat(pid)
	if !ok {
		t.Fatal("ReadStat(self) failed")
	}
	if st.PPID != os.Getppid() {
		t.Errorf("PPID = %d, want %d", st.PPID, os.Getppid())
	}
	if st.Name == "" || strings.ContainsAny(st.Name, "\n\r") {
		t.Errorf("Name = %q", st.Name)
	}
	if len(st.State) != 1 || len(st.Fields) < 4 || st.Fields[0] != st.State {
		t.Errorf("State = %q, Fields = %q", st.State, st.Fields)
	}
	if st.PGID <= 0 || st.Session <= 0 {
		t.Errorf("PGID = %d, Session = %d", st.PGID, st.Session)
	}
}

func TestPIDs(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"1", "2", "10", "04", "1abc", "abc"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "3"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	setProcRoot(t, root)

	got, err := PIDs()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []int{1, 2, 3, 4, 10}
	if !slices.Equal(got, want) {
		t.Fatalf("PIDs() = %v, want %v", got, want)
	}

	setProcRoot(t, filepath.Join(root, "missing"))
	got, err = PIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("PIDs() of a missing directory = %v", got)
	}
}

func TestPIDsSelf(t *testing.T) {
	pids, err := PIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(pids) == 0 {
		t.Fatal("PIDs() returned none")
	}
	found := false
	for _, pid := range pids {
		if pid <= 0 {
			t.Errorf("non-positive pid %d", pid)
		}
		if pid == os.Getpid() {
			found = true
		}
	}
	if !found {
		t.Errorf("PIDs() = %v, missing self %d", pids, os.Getpid())
	}
}

func setProcRoot(t *testing.T, root string) {
	t.Helper()
	old := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = old })
}

func writeStat(t *testing.T, root, pid, stat string) {
	t.Helper()
	dir := filepath.Join(root, pid)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat), 0o644); err != nil {
		t.Fatal(err)
	}
}
