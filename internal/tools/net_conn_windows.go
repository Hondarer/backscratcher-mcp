package tools

import "context"

// connections parses netstat -ano and adds the names of the processes.
func (d *Deps) connections(ctx context.Context) ([]Connection, string, error) {
	res, err := d.runTool(ctx, []string{"netstat", "-ano"}, false)
	if err != nil {
		return nil, "", err
	}
	names, note := socketProcessNames()
	conns := parseNetstat(res.Stdout)
	for i := range conns {
		conns[i].Process = names[conns[i].PID]
	}
	return conns, note, nil
}
