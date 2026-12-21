package tools

import (
	"strings"
	"testing"
)

func TestCompileGrep(t *testing.T) {
	for _, tc := range []struct {
		name, pattern string
		sensitive     bool
		nilRe         bool
		wantErr       bool
		match, miss   string
	}{
		{name: "empty", nilRe: true},
		{name: "empty sensitive", sensitive: true, nilRe: true},
		{name: "insensitive", pattern: "err", match: "ERROR", miss: "warn"},
		{name: "sensitive", pattern: "err", sensitive: true, match: "err", miss: "ERR"},
		{name: "invalid", pattern: "(", wantErr: true},
		{name: "invalid sensitive", pattern: "a(?=b)", sensitive: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			re, err := compileGrep(tc.pattern, tc.sensitive)
			if tc.wantErr {
				if err == nil || !strings.HasPrefix(err.Error(), "invalid grep (Go RE2 syntax): ") {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.nilRe {
				if re != nil {
					t.Fatalf("re = %v, want nil", re)
				}
				return
			}
			if !re.MatchString(tc.match) || re.MatchString(tc.miss) {
				t.Fatalf("%q: match %q / miss %q wrong", tc.pattern, tc.match, tc.miss)
			}
		})
	}
}
