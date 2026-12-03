//go:build !windows && !linux

package proc

// Without /proc, a terminal session is ended through its first process group only.

func killSession(int) {}

func sessionAlive(int) bool { return false }
