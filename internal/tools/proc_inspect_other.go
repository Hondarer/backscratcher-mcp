//go:build !linux && !windows

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func inspectProcess(context.Context, int, bool) (ProcInspectOutput, fdSource, error) {
	return ProcInspectOutput{}, fdSource{}, failure.Errorf(failure.Unsupported, "proc_inspect is supported on Linux and Windows; use proc_list or exec_run with ps and lsof -p")
}
