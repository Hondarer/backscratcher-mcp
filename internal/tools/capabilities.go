package tools

import (
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// Capability describes registration, not the result of checking particular arguments.
type Capability struct {
	Available   bool     `json:"available"`
	Conditional []string `json:"conditional,omitempty"`
}

func (d *Deps) capability(def toolDefinition, ro bool) Capability {
	c := Capability{Available: true}
	name := def.tool.Name
	paths, commands, hosts, sockets := d.Policy.Constraints()
	_, path := def.input.(pathArgs)
	_, entry := def.input.(entryPathArgs)
	_, command := def.input.(commandArgs)
	var own handlerChecks
	if in, ok := def.input.(handlerPolicy); ok {
		own = in.HandlerChecks()
	}
	if d.Policy.ReadOnly && readOnlyCapable[name] {
		c.Conditional = append(c.Conditional, "read_only")
	}
	if paths && (path || entry || own.paths) {
		c.Conditional = append(c.Conditional, "path")
	}
	if commands && command {
		c.Conditional = append(c.Conditional, "command")
	}
	if hosts && own.hosts || sockets && own.sockets {
		c.Conditional = append(c.Conditional, "host")
	}
	if d.Policy.NeedsConfirm(policy.Tool{Name: name, Group: def.group, ReadOnly: ro}) {
		c.Conditional = append(c.Conditional, "confirm")
	}
	return c
}

func (d *Deps) triageHelp() string {
	if d.Policy == nil {
		return ""
	}
	allowed := d.batchTools(definitions(d, false))
	var b strings.Builder
	b.WriteString("\n\n### batch_call preset triage (availability before execution)\n")
	for _, c := range triagePreset() {
		reason, _ := d.batchCheck(c.Tool, allowed)
		if reason == "" {
			reason = "available"
		}
		b.WriteString("\n- " + c.Tool + ": " + reason)
	}
	return b.String()
}
