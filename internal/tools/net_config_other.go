//go:build !linux && !windows

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func (d *Deps) netConfig(context.Context) (hostNetConfig, error) {
	return hostNetConfig{}, failure.Errorf(failure.Unsupported, "net_get_config is supported on Linux and Windows; use exec_run with netstat -rn and cat /etc/resolv.conf")
}
