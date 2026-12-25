package tools

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// A restart whose stop does not finish in time says that the service was not started, and the stop
// and the start share wait_sec.
func TestRestartWithin(t *testing.T) {
	const wait = 2 * time.Second
	started := false
	start := func(time.Duration) error { started = true; return nil }

	err := restartWithin(wait, func(time.Duration) error { return errInProgress }, start)
	if err == nil || errors.Is(err, errInProgress) || started || !strings.Contains(err.Error(), "was not started") {
		t.Errorf("slow stop: started %v, err %v", started, err)
	}
	denied := errors.New("denied")
	if err := restartWithin(wait, func(time.Duration) error { return denied }, start); !errors.Is(err, denied) || started {
		t.Errorf("failed stop: started %v, err %v", started, err)
	}

	var left time.Duration
	err = restartWithin(wait,
		func(d time.Duration) error { time.Sleep(50 * time.Millisecond); return nil },
		func(d time.Duration) error { left = d; return errInProgress })
	if !errors.Is(err, errInProgress) || left > wait-50*time.Millisecond || left < wait/2 {
		t.Errorf("slow start: %v left of %v, err %v", left, wait, err)
	}
	if err := restartWithin(0, func(time.Duration) error { return nil }, func(d time.Duration) error {
		if d < 0 {
			t.Errorf("negative wait %v", d)
		}
		return nil
	}); err != nil {
		t.Error(err)
	}
}
