//go:build !windows

package remotedns

// ServeWatch reports whether this process is the remote DNS cleanup watcher.
// The watcher exists only on Windows; elsewhere this returns false so startup continues.
func ServeWatch() (ran bool, code int) { return false, 0 }
