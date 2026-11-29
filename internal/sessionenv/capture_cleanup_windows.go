//go:build windows

package sessionenv

import (
	"os"
	"time"
)

func removeCaptureDir(dir string) error {
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		err = os.RemoveAll(dir)
		if err == nil {
			return nil
		}
		time.Sleep(time.Duration(attempt+1) * 50 * time.Millisecond)
	}
	return err
}
