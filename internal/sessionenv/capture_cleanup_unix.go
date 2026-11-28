//go:build !windows

package sessionenv

import "os"

func removeCaptureDir(dir string) error { return os.RemoveAll(dir) }
