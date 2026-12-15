//go:build !linux

package tools

import (
	"context"
	"errors"
)

func (d *Deps) schedSystemd(context.Context) ([]SchedJob, []string, error) {
	return nil, nil, errors.New("systemd timers are available on Linux only")
}
