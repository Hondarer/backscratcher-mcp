//go:build !linux && !windows

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func (d *Deps) connections(context.Context) ([]Connection, string, error) {
	return nil, "", failure.Errorf(failure.Unsupported, "net_list_connections is supported on Linux and Windows; use exec_run with lsof -i -nP or netstat")
}
