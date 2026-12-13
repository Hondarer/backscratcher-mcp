//go:build !linux && !windows

package tools

// collectHostInfo fills nothing on systems without a supported source (macOS runs only as the local
// bridge); the common items (now, timezone) are set by the caller.
func collectHostInfo(*SysGetInfoOutput) {}
