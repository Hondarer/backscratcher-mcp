package tools

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestValidateSampleMS(t *testing.T) {
	for _, c := range []struct {
		ms int
		ok bool
	}{{0, true}, {-1, false}, {1, false}, {99, false}, {100, true}, {2500, true}, {5000, true}, {5001, false}} {
		err := validateSampleMS(c.ms)
		if (err == nil) != c.ok {
			t.Errorf("validateSampleMS(%d) = %v, want ok=%v", c.ms, err, c.ok)
		}
		if err != nil && err.Error() != "sample_ms must be 0 or between 100 and 5000" {
			t.Errorf("message %q", err)
		}
	}
}

func TestSampleTwice(t *testing.T) {
	n := 0
	a, b, elapsed, err := sampleTwice(context.Background(), 100, func(context.Context) (int, error) { n++; return n, nil })
	if err != nil || a != 1 || b != 2 {
		t.Fatalf("a=%d b=%d err=%v", a, b, err)
	}
	if elapsed < 100*time.Millisecond || elapsed > 3*time.Second {
		t.Errorf("elapsed %v", elapsed)
	}
	if sampledMS(elapsed) < 100 {
		t.Errorf("sampled_ms %d", sampledMS(elapsed))
	}
}

func TestSampleTwiceCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	start := time.Now()
	reads := 0
	_, _, _, err := sampleTwice(ctx, 5000, func(context.Context) (int, error) { reads++; return 0, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if reads != 1 || time.Since(start) > 2*time.Second {
		t.Errorf("reads=%d after %v", reads, time.Since(start))
	}
}

func TestSampleTwiceFirstReadError(t *testing.T) {
	want := errors.New("boom")
	_, _, _, err := sampleTwice(context.Background(), 100, func(context.Context) (int, error) { return 0, want })
	if !errors.Is(err, want) {
		t.Errorf("err = %v", err)
	}
}

func TestSysGetInfoSampleMSErrors(t *testing.T) {
	d := logDeps()
	for _, ms := range []int{99, 5001, -5} {
		if _, _, err := d.sysGetInfo(context.Background(), nil, SysGetInfoInput{SampleMS: ms}); err == nil {
			t.Errorf("sample_ms %d accepted", ms)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := d.sysGetInfo(ctx, nil, SysGetInfoInput{SampleMS: 100}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled err = %v", err)
	}
}
