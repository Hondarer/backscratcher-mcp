//go:build !linux && !windows

package tools

import (
	"context"
	"errors"
)

func inspectProcess(context.Context, int, bool) (ProcInspectOutput, fdSource, error) {
	return ProcInspectOutput{}, fdSource{}, errors.New("proc_inspect is supported on Linux and Windows; use proc_list or exec_run with ps and lsof -p")
}
