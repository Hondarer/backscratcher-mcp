package tools

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestConfirmStateIsOneTime(t *testing.T) {
	d := &Deps{}
	args := []byte(`{"path":"/x"}`)
	state := d.issueConfirmState("fs_write", args, nil)
	if _, ok := d.consumeConfirmState("fs_write", args, state); !ok {
		t.Fatal("a fresh state was refused")
	}
	if _, ok := d.consumeConfirmState("fs_write", args, state); ok {
		t.Error("a used state was accepted again (replay)")
	}
}

func TestConfirmStateBindings(t *testing.T) {
	d := &Deps{}
	args := []byte(`{"path":"/x"}`)
	state := d.issueConfirmState("fs_write", args, []byte{1, 2, 3, 4})
	parts := strings.Split(state, ".")
	if len(parts) != 3 {
		t.Fatalf("state = %q, want nonce.signature.fingerprint", state)
	}
	for name, tc := range map[string]struct {
		tool  string
		args  []byte
		state string
	}{
		"other tool":           {"fs_remove", args, state},
		"other arguments":      {"fs_write", []byte(`{"path":"/y"}`), state},
		"empty":                {"fs_write", args, ""},
		"forged":               {"fs_write", args, "forged"},
		"no signature":         {"fs_write", args, parts[0]},
		"own nonce":            {"fs_write", args, "00." + parts[1] + "." + parts[2]},
		"tampered signature":   {"fs_write", args, parts[0] + "." + flipHex(parts[1]) + "." + parts[2]},
		"tampered fingerprint": {"fs_write", args, parts[0] + "." + parts[1] + "." + flipHex(parts[2])},
	} {
		if _, ok := d.consumeConfirmState(tc.tool, tc.args, tc.state); ok {
			t.Errorf("%s: accepted", name)
		}
	}
	// Failed attempts do not use the real state up.
	got, ok := d.consumeConfirmState("fs_write", args, state)
	if !ok {
		t.Error("the state was spent by refused attempts")
	}
	if !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Errorf("fingerprint = %x", got)
	}
}

func flipHex(s string) string {
	if s == "" {
		return "00"
	}
	b := []byte(s)
	if b[0] == '0' {
		b[0] = '1'
	} else {
		b[0] = '0'
	}
	return string(b)
}

func TestConfirmStateExpires(t *testing.T) {
	now := time.Now()
	d := &Deps{now: func() time.Time { return now }}
	args := []byte("{}")
	state := d.issueConfirmState("fs_write", args, nil)
	now = now.Add(confirmTTL - time.Second)
	fresh := d.issueConfirmState("fs_write", args, nil) // issuing prunes only what has expired
	if len(d.confirmPending) != 2 {
		t.Errorf("pending = %d, want 2", len(d.confirmPending))
	}
	now = now.Add(2 * time.Second)
	if _, ok := d.consumeConfirmState("fs_write", args, state); ok {
		t.Error("an expired state was accepted")
	}
	_ = d.issueConfirmState("fs_write", args, nil)
	if _, ok := d.confirmPending[strings.Split(state, ".")[0]]; ok {
		t.Error("an expired nonce was kept")
	}
	if _, ok := d.consumeConfirmState("fs_write", args, fresh); !ok {
		t.Error("a state within its lifetime was refused")
	}
}

func TestConfirmStatePendingIsBounded(t *testing.T) {
	d := &Deps{}
	for i := range maxPendingConfirms + 50 {
		d.issueConfirmState("fs_write", []byte(fmt.Sprint(i)), nil)
	}
	if len(d.confirmPending) > maxPendingConfirms {
		t.Errorf("pending = %d", len(d.confirmPending))
	}
}
