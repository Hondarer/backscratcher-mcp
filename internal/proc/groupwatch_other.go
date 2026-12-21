//go:build !linux

package proc

// The group watcher runs on Linux only: on Windows the Job Object of backscratcher ends its
// descendants, and macOS is not a target.

// ServeGroupWatch does nothing on this platform.
func ServeGroupWatch() (ran bool, code int) { return false, 0 }

type groupWatch struct{}

func (*groupWatch) add(int, group) {}

func (*groupWatch) remove(int) {}

// Watch does nothing on this platform.
func (g *Groups) Watch() {}

// Close does nothing on this platform.
func (g *Groups) Close() {}
