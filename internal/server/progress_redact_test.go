package server

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// progressMessages runs a call of tool (exec_run or exec_sudo) that prints for a while and returns the
// progress messages.
func progressMessages(t *testing.T, opt policy.Options, tool string, args map[string]any) []string {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("uses sh")
	}
	var mu sync.Mutex
	var msgs []string
	cs := connectWith(t, opt, &mcp.ClientOptions{
		ProgressNotificationHandler: func(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
			mu.Lock()
			msgs = append(msgs, req.Params.Message)
			mu.Unlock()
		},
	})
	p := &mcp.CallToolParams{Name: tool, Arguments: args}
	p.SetProgressToken("tok")
	if _, err := cs.CallTool(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	return append([]string(nil), msgs...)
}

// The last output line is shown in progress notifications, so redaction applies to it as well.
func TestProgressIsRedacted(t *testing.T) {
	msgs := progressMessages(t, policy.Options{Redact: true, RedactPatterns: []string{`SECRET-[0-9]+`}}, "exec_run",
		map[string]any{"command": "echo token SECRET-12345; sleep 2.5; echo done"})
	var sawLine bool
	for _, m := range msgs {
		if strings.Contains(m, "SECRET-12345") {
			t.Errorf("progress message exposes the secret: %q", m)
		}
		if strings.Contains(m, "last line:") && strings.Contains(m, "[REDACTED]") {
			sawLine = true
		}
	}
	if !sawLine {
		t.Errorf("no progress message showed the redacted last line: %q", msgs)
	}
}

// Output in another character set is shown as the converted text, not as replacement characters.
func TestProgressShowsConvertedOutput(t *testing.T) {
	// "テスト" in Shift_JIS.
	msgs := progressMessages(t, policy.Options{}, "exec_run",
		map[string]any{"command": `printf '\203e\203X\203g\n'; sleep 2.5`, "output_charset": "shift_jis"})
	for _, m := range msgs {
		if strings.Contains(m, "last line: テスト") {
			return
		}
	}
	t.Errorf("no progress message showed the converted last line: %q", msgs)
}
