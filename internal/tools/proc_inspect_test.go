package tools

import "testing"

func TestClassifyFD(t *testing.T) {
	for target, want := range map[string]string{
		"/var/log/syslog":          "file",
		"/dev/null":                "file",
		"socket:[12345]":           "socket",
		"pipe:[777]":               "pipe",
		"anon_inode:[eventpoll]":   "anon_inode",
		"anon_inode:inotify":       "anon_inode",
		"":                         "other",
		"net:[4026531840]":         "other",
		"/memfd:x (deleted)":       "file",
		"relative/not/a/proc/path": "other",
	} {
		if got := classifyFD(target); got != want {
			t.Errorf("classifyFD(%q) = %s, want %s", target, got, want)
		}
	}
}
