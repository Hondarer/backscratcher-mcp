package remotedns

import (
	"errors"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestParseWatchSpec(t *testing.T) {
	zero := formatRuleName([16]byte{})
	if zero != "{00000000-0000-0000-0000-000000000000}" {
		t.Fatalf("formatRuleName(zero) = %s", zero)
	}
	var id [16]byte
	id[0], id[3], id[4], id[5] = 0x0a, 0x0b, 0x0c, 0x0d
	id[6], id[7], id[8], id[9] = 0x0e, 0x0f, 0x10, 0x11
	id[10], id[11], id[12], id[13], id[14], id[15] = 0x12, 0x13, 0x14, 0x15, 0x16, 0x17
	rule := formatRuleName(id)
	const wantName = "{0A00000B-0C0D-0E0F-1011-121314151617}"
	if rule != wantName {
		t.Fatalf("formatRuleName = %s", rule)
	}
	if !ruleNamePattern.MatchString(rule) || !ruleNamePattern.MatchString(zero) {
		t.Fatalf("pattern rejected %s or %s", rule, zero)
	}
	for _, route := range []bool{false, true} {
		s := formatWatchSpec(1, rule, route)
		got, err := parseWatchSpec(s)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		if got.pid != 1 || got.rule != rule || got.route != route {
			t.Fatalf("parse %q = %+v", s, got)
		}
	}
	if n, err := strconv.ParseInt("4294967295", 10, strconv.IntSize); err == nil {
		s := formatWatchSpec(int(n), rule, true)
		got, err := parseWatchSpec(s)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		if got.pid != 0xffffffff || !got.route || got.rule != rule {
			t.Fatalf("parse %q = %+v", s, got)
		}
	}
	max := "4294967295;" + rule + ";0"
	got, err := parseWatchSpec(max)
	if err != nil || got.pid != 0xffffffff || got.route || got.rule != rule {
		t.Fatalf("parse %q = %+v, %v", max, got, err)
	}
	bad := []string{
		"",
		"1",
		"1;" + rule,
		"1;" + rule + ";0;extra",
		"0;" + rule + ";0",
		"01;" + rule + ";0",
		"+1;" + rule + ";1",
		"-1;" + rule + ";0",
		"4294967296;" + rule + ";0",
		"1;" + strings.ToLower(rule) + ";0",
		"1;{NOT-A-GUID};0",
		"1;;0",
		"1;" + rule + ";2",
		"1;" + rule + ";true",
		"1;" + rule + ";",
		";" + rule + ";0",
		"1;" + rule + ";0 ",
		" 1;" + rule + ";0",
	}
	for _, s := range bad {
		if _, err := parseWatchSpec(s); !errors.Is(err, errWatchSpec) {
			t.Errorf("parse %q err = %v, want errWatchSpec", s, err)
		}
	}
}

func TestServeWatchInactive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a valid specification would run the watcher")
	}
	t.Setenv(watchEnv, formatWatchSpec(1, formatRuleName([16]byte{1}), true))
	ran, code := ServeWatch()
	if ran || code != 0 {
		t.Fatalf("ServeWatch() = %v, %d", ran, code)
	}
}
