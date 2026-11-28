package proc

import "strings"

// envValue reads a value from the composed child environment rather than the host environment.
// This is required for argv lookup because session setup can change PATH and PATHEXT.
func envValue(env []string, name string, foldCase bool) string {
	var value string
	for _, kv := range env {
		key, val, ok := strings.Cut(kv, "=")
		if ok && (key == name || (foldCase && strings.EqualFold(key, name))) {
			value = val
		}
	}
	return value
}
