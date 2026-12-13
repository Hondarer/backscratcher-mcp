package tools

import "github.com/hondarer/backscratcher-mcp/internal/diskfree"

// availableBytes returns the space available to this user (honoring quotas) on the volume containing path.
func availableBytes(path string) (uint64, bool) { return diskfree.Available(path) }
