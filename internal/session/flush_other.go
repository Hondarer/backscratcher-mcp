//go:build !windows && !linux && !darwin

package session

import "os"

// flushInput does nothing on this platform; lines read before a question are still dropped.
func flushInput(*os.File) {}
