//go:build !linux && !windows

package tools

import "net"

// readIfStats has no source on this OS; stats is omitted.
func readIfStats([]net.Interface) map[string]IfStats { return nil }
