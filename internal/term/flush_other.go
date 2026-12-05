//go:build !windows && !linux && !darwin

package term

import "os"

// FlushInput does nothing on this platform; lines read before a question are still dropped.
func FlushInput(*os.File) {}
