package tools

import (
	"fmt"
	"regexp"
)

// compileGrep compiles the grep argument of a tool. An empty pattern gives nil (no filter). Unless
// caseSensitive is set, the pattern matches case-insensitively.
func compileGrep(pattern string, caseSensitive bool) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	if !caseSensitive {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid grep (Go RE2 syntax): %w", err)
	}
	return re, nil
}
