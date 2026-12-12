package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
)

// syncBuffer is a log destination safe for concurrent use.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// TestRunContinuesWhenKillChildrenOnExitFails checks that a failing Job Object setup only logs a
// warning and the server still answers initialize.
func TestRunContinuesWhenKillChildrenOnExitFails(t *testing.T) {
	oldKill, oldIn, oldOut, oldLogOut := killChildrenOnExit, os.Stdin, os.Stdout, log.Writer()
	killChildrenOnExit = func() error { return errors.New("assign backscratcher to the job object: injected") }
	var logs syncBuffer
	log.SetOutput(&logs)
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin, os.Stdout = inR, outW
	restore := func() {
		killChildrenOnExit, os.Stdin, os.Stdout = oldKill, oldIn, oldOut
		log.SetOutput(oldLogOut)
	}
	defer restore()

	cfg := config.Default()
	cfg.LogFile = ""
	done := make(chan error, 1)
	go func() { done <- run(cfg) }()

	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"jobwarn-test","version":"1"}}}` + "\n"
	if _, err := io.WriteString(inW, req); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(outR)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			var m struct {
				ID *int `json:"id"`
			}
			if json.Unmarshal(sc.Bytes(), &m) == nil && m.ID != nil && *m.ID == 1 {
				got <- sc.Text()
				return
			}
		}
		got <- ""
	}()
	select {
	case res := <-got:
		if !strings.Contains(res, `"serverInfo"`) {
			t.Errorf("initialize response = %q", res)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("no initialize response")
	}
	inW.Close()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("run did not return after standard input closed")
	}
	// Restore before reading so no later log write races with the buffer check.
	restore()
	outW.Close()
	want := "warning: commands may outlive backscratcher if it is killed: assign backscratcher to the job object: injected"
	if !strings.Contains(logs.String(), want) {
		t.Errorf("log = %q, want it to contain %q", logs.String(), want)
	}
}
