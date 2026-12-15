//go:build !linux && !windows

package tools

import "errors"

// collectHostInfo fills nothing on systems without a supported source (macOS runs only as the local
// bridge); the common items (now, timezone) are set by the caller.
func collectHostInfo(*SysGetInfoOutput) {}

// readCPUTimes is not supported here.
func readCPUTimes() (cpuTimes, error) { return cpuTimes{}, errors.ErrUnsupported }
