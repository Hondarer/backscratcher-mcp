package main

import (
	"regexp"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
)

// shell is the quoting rule of a command line printed for a user to paste.
type shell int

const (
	shellPOSIX      shell = iota // sh, bash, zsh
	shellPowerShell              // PowerShell (Windows)
)

// plainWord matches a word that no POSIX shell or PowerShell treats specially. The comma is not
// in it: PowerShell reads a comma as an array operator.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_@%+=:./-]+$`)

// plainArg reports whether a target option can be written as it is in a command line and in a
// file of any agent. Other options (spaces, quotes, $, \ and the like) go through --args-b64.
func plainArg(s string) bool { return plainWord.MatchString(s) }

// quote returns word quoted for the shell. A word without special characters is not quoted.
func (sh shell) quote(word string) string {
	if plainWord.MatchString(word) {
		return word
	}
	// Single quotes keep every character as it is in both; the quote itself is written as '\''
	// in POSIX shells and as '' in PowerShell.
	if sh == shellPowerShell {
		return "'" + strings.ReplaceAll(word, "'", "''") + "'"
	}
	return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
}

// line quotes the words of a command line. In PowerShell, a quoted first word is a string, so the
// call operator & runs it.
func (sh shell) line(words []string) string {
	q := make([]string, len(words))
	for i, w := range words {
		q[i] = sh.quote(w)
	}
	if sh == shellPowerShell && len(q) > 0 && q[0] != words[0] {
		q[0] = "& " + q[0]
	}
	return strings.Join(q, " ")
}

func jsonString(s string) string { return string(argsb64.JSON(s)) }

// jsonArray writes the strings as one JSON line, with a space after each comma.
func jsonArray(a []string) string {
	q := make([]string, len(a))
	for i, s := range a {
		q[i] = jsonString(s)
	}
	return "[" + strings.Join(q, ", ") + "]"
}
