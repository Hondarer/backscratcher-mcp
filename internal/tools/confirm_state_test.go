package tools

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestConfirmStateIsOneTime(t *testing.T) {
	d := &Deps{}
	args := []byte(`{"path":"/x"}`)
	state := d.issueConfirmState("fs_write", args)
	if !d.consumeConfirmState("fs_write", args, state) {
		t.Fatal("a fresh state was refused")
	}
	if d.consumeConfirmState("fs_write", args, state) {
		t.Error("a used state was accepted again (replay)")
	}
}

func TestConfirmStateBindings(t *testing.T) {
	d := &Deps{}
	args := []byte(`{"path":"/x"}`)
	state := d.issueConfirmState("fs_write", args)
	for name, tc := range map[string]struct {
		tool  string
		args  []byte
		state string
	}{
		"other tool":      {"fs_remove", args, state},
		"other arguments": {"fs_write", []byte(`{"path":"/y"}`), state},
		"empty":           {"fs_write", args, ""},
		"forged":          {"fs_write", args, "forged"},
		"no signature":    {"fs_write", args, strings.Split(state, ".")[0]},
		"own nonce":       {"fs_write", args, "00." + strings.Split(state, ".")[1]},
	} {
		if d.consumeConfirmState(tc.tool, tc.args, tc.state) {
			t.Errorf("%s: accepted", name)
		}
	}
	// Failed attempts do not use the real state up.
	if !d.consumeConfirmState("fs_write", args, state) {
		t.Error("the state was spent by refused attempts")
	}
}

func TestConfirmStateExpires(t *testing.T) {
	now := time.Now()
	d := &Deps{now: func() time.Time { return now }}
	args := []byte("{}")
	state := d.issueConfirmState("fs_write", args)
	now = now.Add(confirmTTL - time.Second)
	fresh := d.issueConfirmState("fs_write", args) // issuing prunes only what has expired
	if len(d.confirmPending) != 2 {
		t.Errorf("pending = %d, want 2", len(d.confirmPending))
	}
	now = now.Add(2 * time.Second)
	if d.consumeConfirmState("fs_write", args, state) {
		t.Error("an expired state was accepted")
	}
	_ = d.issueConfirmState("fs_write", args)
	if _, ok := d.confirmPending[strings.Split(state, ".")[0]]; ok {
		t.Error("an expired nonce was kept")
	}
	if !d.consumeConfirmState("fs_write", args, fresh) {
		t.Error("a state within its lifetime was refused")
	}
}

func TestConfirmStatePendingIsBounded(t *testing.T) {
	d := &Deps{}
	for i := range maxPendingConfirms + 50 {
		d.issueConfirmState("fs_write", []byte(fmt.Sprint(i)))
	}
	if len(d.confirmPending) > maxPendingConfirms {
		t.Errorf("pending = %d", len(d.confirmPending))
	}
}
