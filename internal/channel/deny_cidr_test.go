package channel

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestDialOptionsCarriesDenyCIDRs(t *testing.T) {
	var targetOpt Options
	targetOpt.Features = []string{ForwardLocal}
	got := make(chan []string, 2)
	targetOpt.Handle(KindForward, func(ctx context.Context, in *Incoming) {
		got <- append([]string(nil), in.DenyCIDRs...)
		in.Reject(CodeNotAllowed)
	})
	bridge, _ := pair(t, Options{Features: []string{ForwardLocal}}, targetOpt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	want := []string{"10.0.0.0/8", "127.0.0.0/8"}
	// Forward must be non-zero: the target accepts a local forward only for a real forward id.
	_, err := bridge.DialOptions(ctx, DialOptions{Kind: KindForward, Host: "example.com", Port: 80, Forward: 1, DenyCIDRs: want})
	if Code(err) != CodeNotAllowed {
		t.Fatal(err)
	}
	select {
	case cidrs := <-got:
		if !slices.Equal(cidrs, want) {
			t.Fatalf("deny_cidrs = %v", cidrs)
		}
	case <-ctx.Done():
		t.Fatal("no incoming")
	}
	_, err = bridge.Dial(ctx, KindForward, "example.com", 80, 1)
	if Code(err) != CodeNotAllowed {
		t.Fatal(err)
	}
	select {
	case cidrs := <-got:
		if len(cidrs) != 0 {
			t.Fatalf("Dial sent deny_cidrs %v", cidrs)
		}
	case <-ctx.Done():
		t.Fatal("no second incoming")
	}
}
