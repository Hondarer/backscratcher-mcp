//go:build !windows

package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// The registry exists only on Windows. The tools are registered only on Windows.

var errNoRegistry = failure.Errorf(failure.Unsupported, "the registry exists only on Windows")

func (d *Deps) regRead(context.Context, *mcp.CallToolRequest, RegReadInput) (*mcp.CallToolResult, RegReadOutput, error) {
	return nil, RegReadOutput{}, errNoRegistry
}

func (d *Deps) regWrite(context.Context, *mcp.CallToolRequest, RegWriteInput) (*mcp.CallToolResult, RegWriteOutput, error) {
	return nil, RegWriteOutput{}, errNoRegistry
}

func (d *Deps) regDelete(context.Context, *mcp.CallToolRequest, RegDeleteInput) (*mcp.CallToolResult, RegDeleteOutput, error) {
	return nil, RegDeleteOutput{}, errNoRegistry
}
