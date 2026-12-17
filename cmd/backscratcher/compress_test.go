package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The bridge writes one line about compression after the negotiation; the target's --no-compress
// and the bridge's --compress decide it.
func TestCompressionNegotiationOverProcesses(t *testing.T) {
	binary := build(t)
	for _, tc := range []struct {
		name   string
		bridge []string
		target []string
		want   string
	}{
		{"default", nil, nil, "backscratcher: channel compression: zstd (level default)"},
		{"level", []string{"--compress", "fastest"}, nil, "backscratcher: channel compression: zstd (level fastest)"},
		{"off", []string{"--compress", "off"}, nil, "backscratcher: channel compression: off (--compress off)"},
		{"refused", nil, []string{"--no-compress"}, "backscratcher: channel compression: off (the target refuses compression (--no-compress))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			args := append([]string{"bridge", "--no-log"}, tc.bridge...)
			args = append(args, "--", binary, "--mcp", "--no-log")
			args = append(args, tc.target...)
			cmd := exec.CommandContext(ctx, binary, args...)
			var stderr syncBuffer
			cmd.Stderr = &stderr
			cs, err := mcp.NewClient(&mcp.Implementation{Name: "compress-test"}, nil).Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer cs.Close()
			if got := stderr.String(); !strings.Contains(got, tc.want+"\n") {
				t.Errorf("stderr %q does not contain %q", got, tc.want)
			}
		})
	}
	var stderr bytes.Buffer
	cmd := exec.Command(binary, "bridge", "--compress", "max", "--", binary, "--mcp")
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 || !strings.Contains(stderr.String(), "--compress must be off, fastest, default or better") {
		t.Errorf("unknown level: %v %q", err, stderr.String())
	}
}
