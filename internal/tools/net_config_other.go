//go:build !linux && !windows

package tools

import (
	"context"
	"errors"
)

func (d *Deps) netConfig(context.Context) (hostNetConfig, error) {
	return hostNetConfig{}, errors.New("net_get_config is supported on Linux and Windows; use exec_run with netstat -rn and cat /etc/resolv.conf")
}
