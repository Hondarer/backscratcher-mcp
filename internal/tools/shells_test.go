package tools

import (
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// The shell argument descriptions list the shells of proc's table, filled in at registration.
func TestShellDescriptionsComeFromTheTable(t *testing.T) {
	for name, schema := range map[string]*jsonschema.Schema{
		"exec_run":  inputSchema[CommandSpec](),
		"env_init":  inputSchema[EnvInitInput](),
		"job_start": inputSchema[JobStartInput](),
	} {
		if schema == nil {
			t.Fatalf("%s: no schema with the shells filled in", name)
		}
		desc := schema.Properties["shell"].Description
		if strings.Contains(desc, shellsPlaceholder) || !strings.Contains(desc, proc.ShellsDescription()) {
			t.Errorf("%s shell description = %q", name, desc)
		}
	}
	if inputSchema[ProcListInput]() != nil {
		t.Error("a schema without the placeholder is replaced")
	}
}
