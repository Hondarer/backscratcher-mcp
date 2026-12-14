package limit

import (
	"math"
	"strings"
	"testing"
)

func TestBufferWithinLimit(t *testing.T) {
	b := NewBuffer(16)
	b.Write([]byte("hello "))
	b.Write([]byte("world"))
	if got := b.String(); got != "hello world" {
		t.Fatalf("String() = %q", got)
	}
	if b.Truncated() {
		t.Fatal("Truncated() = true, want false")
	}
}

func TestBufferKeepsHeadAndTail(t *testing.T) {
	b := NewBuffer(10)
	for i := 0; i < 100; i++ {
		b.Write([]byte("0123456789"))
	}
	got := b.String()
	if !b.Truncated() {
		t.Fatal("Truncated() = false, want true")
	}
	if !strings.HasPrefix(got, "01234") || !strings.HasSuffix(got, "56789") {
		t.Fatalf("String() = %q", got)
	}
	if !strings.Contains(got, marker(990)) {
		t.Fatalf("String() = %q, want marker for 990 bytes", got)
	}
}

func TestRingRead(t *testing.T) {
	r := NewRing(4)
	r.Write([]byte("abcdefghij")) // exceeds 2*max, so the head is dropped
	data, next, dropped := r.Read(0, 100)
	if data != "ghij" || next != 10 || dropped != 6 {
		t.Fatalf("Read(0) = %q, %d, %d", data, next, dropped)
	}
	data, next, dropped = r.Read(next, 100)
	if data != "" || next != 10 || dropped != 0 {
		t.Fatalf("Read(10) = %q, %d, %d", data, next, dropped)
	}
	// An unbounded n reads everything retained after the offset.
	data, next, _ = r.Read(8, math.MaxInt)
	if data != "ij" || next != 10 {
		t.Fatalf("Read(8, MaxInt) = %q, %d", data, next)
	}
}

func TestRingChanged(t *testing.T) {
	r := NewRing(64)
	// A write before anyone waits must not close the channel Changed returns later.
	r.Write([]byte("before"))
	ch := r.Changed()
	select {
	case <-ch:
		t.Fatal("Changed closed before Write")
	default:
	}
	r.Write([]byte("x"))
	select {
	case <-ch:
	default:
		t.Fatal("Write did not close Changed")
	}
	next := r.Changed()
	if next == ch {
		t.Fatal("Changed returned the closed channel")
	}
	select {
	case <-next:
		t.Fatal("fresh channel is already closed")
	default:
	}
	r.Write([]byte("y"))
	select {
	case <-next:
	default:
		t.Fatal("later Write did not close the fresh channel")
	}
}

func TestRingReadKeepsCharacters(t *testing.T) {
	r := NewRing(100)
	r.Write([]byte("あい")) // 6 bytes
	data, next, _ := r.Read(0, 4)
	if data != "あ" || next != 3 {
		t.Fatalf("Read(0, 4) = %q, %d", data, next)
	}
	data, next, _ = r.Read(next, 4)
	if data != "い" || next != 6 {
		t.Fatalf("Read(3, 4) = %q, %d", data, next)
	}
}
