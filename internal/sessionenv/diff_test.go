package sessionenv

import (
	"reflect"
	"runtime"
	"testing"
)

func TestDiff(t *testing.T) {
	before := map[string]string{
		"KEEP": "same", "UNCHANGED": "same", "CHANGE": "old", "REMOVE": "value",
		"PWD": "old", "OLDPWD": "old", "SHLVL": "1", "_": "old", "BACKSCRATCHER_ENV_CAPTURE": "old",
		"BACKSCRATCHER_ENV_CAPTURE_EXE": "old", "PSModulePath": "old", "PSExecutionPolicyPreference": "old",
		"=C:": "C:\\Windows", "INVALID": "bad\xff",
	}
	after := map[string]string{
		"KEEP": "same", "UNCHANGED": "same", "CHANGE": "new", "ADDED": "value",
		"PWD": "new", "OLDPWD": "new", "SHLVL": "2", "_": "new",
		"BACKSCRATCHER_ENV_CAPTURE": "new", "BACKSCRATCHER_ENV_CAPTURE_EXE": "new",
		"PSModulePath": "new", "PSExecutionPolicyPreference": "new",
		"=ExitCode": "7", "INVALID": "bad\xff", "BAD\xff": "value",
	}
	snapshot := Diff(before, after)
	if !reflect.DeepEqual(snapshot.Added, []string{"ADDED"}) {
		t.Errorf("Added = %q", snapshot.Added)
	}
	if !reflect.DeepEqual(snapshot.Changed, []string{"CHANGE"}) {
		t.Errorf("Changed = %q", snapshot.Changed)
	}
	if !reflect.DeepEqual(snapshot.Removed, []string{"REMOVE"}) {
		t.Errorf("Removed = %q", snapshot.Removed)
	}
	if snapshot.Set["ADDED"] != "value" || snapshot.Set["CHANGE"] != "new" {
		t.Errorf("Set = %#v", snapshot.Set)
	}
	if len(snapshot.Set) != 2 {
		t.Errorf("Set has excluded or unchanged names: %#v", snapshot.Set)
	}
}

func TestDiffNameCase(t *testing.T) {
	snapshot := Diff(map[string]string{"Path": "old", "KEEP": "value"}, map[string]string{"PATH": "new", "keep": "value"})
	if runtime.GOOS == "windows" {
		if !reflect.DeepEqual(snapshot.Changed, []string{"PATH"}) || len(snapshot.Added) != 0 || len(snapshot.Removed) != 0 {
			t.Fatalf("case-insensitive diff = %#v", snapshot)
		}
		if snapshot.Set["PATH"] != "new" {
			t.Fatalf("Set did not retain captured spelling: %#v", snapshot.Set)
		}
	} else {
		if !reflect.DeepEqual(snapshot.Added, []string{"PATH", "keep"}) ||
			!reflect.DeepEqual(snapshot.Removed, []string{"KEEP", "Path"}) {
			t.Fatalf("case-sensitive diff = %#v", snapshot)
		}
	}
}

func TestSnapshotApply(t *testing.T) {
	snapshot := &Snapshot{
		Set:   map[string]string{"A": "new", "D": "last", "C": "first"},
		Unset: []string{"B"},
	}
	base := []string{"A=old", "B=remove", "C=old", "KEEP=value", "=C:=C:\\Windows"}
	got := snapshot.Apply(base)
	want := []string{"KEEP=value", "=C:=C:\\Windows", "A=new", "C=first", "D=last"}
	if runtime.GOOS != "windows" {
		base = append(base, "a=case")
		got = snapshot.Apply(base)
		want = []string{"KEEP=value", "=C:=C:\\Windows", "a=case", "A=new", "C=first", "D=last"}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Apply() = %q, want %q", got, want)
	}
	got[0] = "mutated"
	if base[0] != "A=old" {
		t.Fatalf("Apply mutated its input: %q", base)
	}
}
