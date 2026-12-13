package channel

import (
	"context"
	"testing"
	"time"
)

// file_transfer is the one feature that the target may leave out: the negotiation then succeeds
// and the bridge sees that it was not negotiated, so that it can say so and offer no transfers.
func TestFileTransferNegotiation(t *testing.T) {
	for _, tc := range []struct {
		name               string
		requested, allowed []string
		active             bool
	}{
		{"both ends", []string{FileTransfer}, []string{FileTransfer}, true},
		{"target does not permit it", []string{FileTransfer}, nil, false},
		{"bridge does not request it", nil, []string{FileTransfer}, false},
		{"with another feature", []string{FileTransfer, ForwardLocal}, []string{FileTransfer, ForwardLocal}, true},
		{"target permits only the other", []string{FileTransfer, ForwardLocal}, []string{ForwardLocal}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bridge, target := pair(t, Options{Features: tc.requested}, Options{Features: tc.allowed})
			if bridge.Has(FileTransfer) != tc.active || target.Has(FileTransfer) != tc.active {
				t.Errorf("file_transfer active: bridge %v, target %v, want %v", bridge.Has(FileTransfer), target.Has(FileTransfer), tc.active)
			}
		})
	}
}

// A feature that the target requires still fails the negotiation, file_transfer next to it or not.
func TestFileTransferDoesNotWeakenOtherFeatures(t *testing.T) {
	be, te := negotiate(t, Options{Features: []string{FileTransfer}}, Options{Features: []string{FileTransfer, HTTPProxy}})
	if be == nil || te == nil {
		t.Fatalf("negotiation without the proxy the target requires: bridge %v, target %v", be, te)
	}
}

func TestTransferStreamRoundTrip(t *testing.T) {
	var target Options
	target.Enable(FileTransfer)
	target.Handle(KindTransfer, echo)
	bridge, _ := pair(t, Options{Features: []string{FileTransfer}}, target)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// Larger than the window: the data keeps flowing without an answer per block.
	if err := roundTrip(c, make([]byte, 6<<20)); err != nil {
		t.Fatal(err)
	}
}

// A bridge that opens a transfer stream although the target did not negotiate file_transfer gets
// no stream, and the session ends.
func TestTransferStreamNeedsTheFeature(t *testing.T) {
	var target Options
	target.Handle(KindTransfer, echo)
	bridge, _ := pair(t, Options{Features: []string{FileTransfer}}, target)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0); err == nil {
		c.Close()
		t.Fatal("a transfer stream was opened without the feature")
	}
}

func TestAcceptableTransferStreams(t *testing.T) {
	target := &Conn{features: set([]string{FileTransfer})}
	bridge := &Conn{bridge: true, features: set([]string{FileTransfer, ForwardRemote, ForwardLocal})}
	for _, tc := range []struct {
		name string
		c    *Conn
		f    Frame
		want bool
	}{
		{"bridge to target", target, Frame{Kind: KindTransfer}, true},
		{"with a destination", target, Frame{Kind: KindTransfer, Host: "example.com", Port: 443}, false},
		{"with a forward", target, Frame{Kind: KindTransfer, Forward: 1}, false},
		{"feature not negotiated", &Conn{features: set([]string{ForwardLocal})}, Frame{Kind: KindTransfer}, false},
		{"target to bridge", bridge, Frame{Kind: KindTransfer}, false},
	} {
		if got := tc.c.acceptable(tc.f); got != tc.want {
			t.Errorf("%s: acceptable = %v, want %v", tc.name, got, tc.want)
		}
	}
}
