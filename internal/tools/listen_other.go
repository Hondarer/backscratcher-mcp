//go:build !linux && !windows

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func (d *Deps) listeners(context.Context) ([]Listener, string, error) {
	return nil, "", failure.Errorf(failure.Unsupported, "net_list_listeners is supported on Linux and Windows; use exec_run with lsof -iTCP -sTCP:LISTEN -nP or netstat")
}
