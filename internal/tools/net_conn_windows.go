package tools

import "context"

// connections parses netstat -ano and resolves process names via tasklist.
func (d *Deps) connections(ctx context.Context) ([]Connection, string, error) {
	res, err := d.runTool(ctx, []string{"netstat", "-ano"}, false)
	if err != nil {
		return nil, "", err
	}
	names := d.processNames(ctx)
	conns := parseNetstat(res.Stdout)
	for i := range conns {
		conns[i].Process = names[conns[i].PID]
	}
	return conns, "", nil
}
