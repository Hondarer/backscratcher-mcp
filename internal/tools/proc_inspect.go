package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- proc_inspect ----

// ProcInspectInput is the input of proc_inspect.
type ProcInspectInput struct {
	PID        int   `json:"pid" jsonschema:"process id to inspect"`
	IncludeFDs *bool `json:"include_fds,omitempty" jsonschema:"list open file descriptors (default true)"`
	MaxFDs     int   `json:"max_fds,omitempty" jsonschema:"maximum open_fds returned (default 200, max 2000)"`
	Offset     int   `json:"offset,omitempty" jsonschema:"open_fds to skip, from next_offset of a truncated result"`
}

// maxInspectFDs caps max_fds of proc_inspect.
const maxInspectFDs = 2000

// FDInfo is an open file descriptor.
type FDInfo struct {
	FD     int    `json:"fd"`
	Type   string `json:"type" jsonschema:"file, socket, pipe, anon_inode or other"`
	Target string `json:"target,omitempty" jsonschema:"path, or socket:[inode], pipe:[inode], anon_inode:name"`
}

// ProcInspectOutput is the output of proc_inspect.
type ProcInspectOutput struct {
	PID               int      `json:"pid"`
	PPID              int      `json:"ppid"`
	Name              string   `json:"name"`
	User              string   `json:"user,omitempty"`
	State             string   `json:"state,omitempty"`
	Exe               string   `json:"exe,omitempty"`
	Cwd               string   `json:"cwd,omitempty"`
	CommandLine       string   `json:"command_line,omitempty"`
	Threads           int      `json:"threads"`
	CPUTimeMS         int64    `json:"cpu_time_ms" jsonschema:"user plus kernel CPU time so far"`
	RSSBytes          uint64   `json:"rss_bytes" jsonschema:"resident memory (Windows: working set)"`
	VSZBytes          uint64   `json:"vsz_bytes" jsonschema:"virtual memory size (Windows: committed private memory)"`
	SwapBytes         uint64   `json:"swap_bytes"`
	Cgroup            string   `json:"cgroup,omitempty"`
	OpenFDs           []FDInfo `json:"open_fds"`
	TotalFDs          int      `json:"total_fds"`
	FDsTruncated      bool     `json:"fds_truncated,omitempty"`
	NextOffset        int      `json:"next_offset,omitempty" jsonschema:"offset that continues a truncated open_fds list"`
	UnsupportedFields []string `json:"unsupported_fields,omitempty" jsonschema:"fields this OS cannot report or this process did not let the caller read; they are zero or empty"`
	Note              string   `json:"note,omitempty"`
}

// fdSource lists the open descriptors of a process. at reads descriptor i (0 <= i < total) only when
// asked, so that a page does not read the targets of the descriptors before it.
type fdSource struct {
	total int
	at    func(i int) FDInfo
}

func (d *Deps) procInspect(ctx context.Context, _ *mcp.CallToolRequest, in ProcInspectInput) (*mcp.CallToolResult, ProcInspectOutput, error) {
	if in.PID <= 0 {
		return nil, ProcInspectOutput{}, fmt.Errorf("pid must be positive, got %d", in.PID)
	}
	if in.Offset < 0 {
		return nil, ProcInspectOutput{}, fmt.Errorf("offset must not be negative")
	}
	withFDs := in.IncludeFDs == nil || *in.IncludeFDs
	out, fds, err := inspectProcess(ctx, in.PID, withFDs)
	if err != nil {
		return nil, ProcInspectOutput{}, err
	}
	out.OpenFDs = []FDInfo{}
	out.TotalFDs = fds.total
	limit := d.Cfg.MaxOutputBytes
	if limit >= 0 {
		b, _ := json.Marshal(out)
		limit = max(limit-len(b), 0)
	}
	pg := newPager(in.Offset, countArg(in.MaxFDs, 200, maxInspectFDs), limit)
	for i := 0; i < fds.total; i++ {
		if err := ctx.Err(); err != nil {
			return nil, ProcInspectOutput{}, err
		}
		if pg.skipping() {
			pg.pass()
			continue
		}
		fd := fds.at(i)
		include, stop := pg.take(fd)
		if stop {
			break
		}
		if include {
			out.OpenFDs = append(out.OpenFDs, fd)
		}
	}
	out.FDsTruncated, out.NextOffset = pg.truncated, pg.next()
	return nil, out, nil
}

// classifyFD returns the type of a descriptor from the target of its /proc/<pid>/fd link.
func classifyFD(target string) string {
	switch {
	case strings.HasPrefix(target, "socket:["):
		return "socket"
	case strings.HasPrefix(target, "pipe:["):
		return "pipe"
	case strings.HasPrefix(target, "anon_inode:"):
		return "anon_inode"
	case strings.HasPrefix(target, "/"):
		return "file"
	}
	return "other"
}
