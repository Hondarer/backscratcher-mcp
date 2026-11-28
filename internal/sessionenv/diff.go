package sessionenv

import (
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Snapshot is an immutable environment diff once stored by its owner.
type Snapshot struct {
	Set       map[string]string
	Unset     []string
	Added     []string
	Changed   []string
	Removed   []string
	Shell     string
	CreatedAt time.Time
}

type variable struct {
	name  string
	value string
}

// Diff computes sorted changes from the environment captured before setup to the environment after.
func Diff(beforeEnv, afterEnv map[string]string) *Snapshot {
	before := parseEnvironment(beforeEnv)
	after := make(map[string]variable, len(afterEnv))
	names := make([]string, 0, len(afterEnv))
	for name := range afterEnv {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		value := afterEnv[name]
		if !validVariable(name, value) || excluded(name) {
			continue
		}
		after[canonicalName(name)] = variable{name: name, value: value}
	}

	snapshot := &Snapshot{Set: make(map[string]string)}
	for key, current := range after {
		previous, exists := before[key]
		if !exists {
			snapshot.Set[current.name] = current.value
			snapshot.Added = append(snapshot.Added, current.name)
		} else if previous.value != current.value {
			snapshot.Set[current.name] = current.value
			snapshot.Changed = append(snapshot.Changed, current.name)
		}
	}
	for key, previous := range before {
		if _, exists := after[key]; !exists {
			snapshot.Unset = append(snapshot.Unset, previous.name)
			snapshot.Removed = append(snapshot.Removed, previous.name)
		}
	}
	sort.Strings(snapshot.Added)
	sort.Strings(snapshot.Changed)
	sort.Strings(snapshot.Removed)
	sort.Strings(snapshot.Unset)
	return snapshot
}

// Apply returns base with removed and replaced variables omitted and Set appended in name order.
func (s *Snapshot) Apply(base []string) []string {
	if s == nil {
		return slices.Clone(base)
	}
	remove := make(map[string]struct{}, len(s.Unset)+len(s.Set))
	for _, name := range s.Unset {
		remove[canonicalName(name)] = struct{}{}
	}
	for name := range s.Set {
		remove[canonicalName(name)] = struct{}{}
	}
	out := make([]string, 0, len(base)+len(s.Set))
	for _, entry := range base {
		name, _, ok := strings.Cut(entry, "=")
		if !ok {
			out = append(out, entry)
			continue
		}
		if _, found := remove[canonicalName(name)]; found {
			continue
		}
		out = append(out, entry)
	}
	names := make([]string, 0, len(s.Set))
	for name := range s.Set {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		out = append(out, name+"="+s.Set[name])
	}
	return out
}

func parseEnvironment(entries map[string]string) map[string]variable {
	env := make(map[string]variable, len(entries))
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		value := entries[name]
		if !validVariable(name, value) || excluded(name) {
			continue
		}
		env[canonicalName(name)] = variable{name: name, value: value}
	}
	return env
}

func validVariable(name, value string) bool {
	return name != "" && utf8.ValidString(name) && utf8.ValidString(value)
}

func excluded(name string) bool {
	if strings.HasPrefix(name, "=") {
		return true
	}
	for _, excludedName := range []string{
		"PWD", "OLDPWD", "SHLVL", "_", captureEnvName, captureExeEnvName,
		"PSModulePath", "PSExecutionPolicyPreference",
	} {
		if equalName(name, excludedName) {
			return true
		}
	}
	return false
}

func canonicalName(name string) string {
	if runtime.GOOS != "windows" {
		return name
	}
	var folded strings.Builder
	for _, r := range name {
		canonical := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next < canonical {
				canonical = next
			}
		}
		folded.WriteRune(canonical)
	}
	return folded.String()
}

func equalName(left, right string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(left, right)
	}
	return left == right
}
