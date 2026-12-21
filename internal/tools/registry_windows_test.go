package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// cancelAfter is a context whose Err returns nil for the first left calls and context.Canceled after
// them, so that a test can cancel at a fixed check without timing.
type cancelAfter struct {
	context.Context
	left int
}

func (c *cancelAfter) Err() error {
	if c.left <= 0 {
		return context.Canceled
	}
	c.left--
	return nil
}

// newRegTestKey creates a uniquely named key under HKCU\Software and returns its path below HKCU.
// The whole tree is removed when the test ends.
func newRegTestKey(t *testing.T) string {
	t.Helper()
	path := fmt.Sprintf(`Software\backscratcher-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	k, existed, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	k.Close()
	if existed { // not created by this test: leave it alone
		t.Fatalf("%s already exists", path)
	}
	t.Cleanup(func() {
		if err := removeRegTestTree(path); err != nil {
			t.Errorf("cleanup of %s: %v", path, err)
		}
	})
	return path
}

// removeRegTestTree removes the key and everything below it without the code under test.
// A missing key is not an error.
func removeRegTestTree(path string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	subs, err := k.ReadSubKeyNames(-1)
	k.Close()
	if err != nil {
		return err
	}
	for _, s := range subs {
		if err := removeRegTestTree(path + `\` + s); err != nil {
			return err
		}
	}
	return registry.DeleteKey(registry.CURRENT_USER, path)
}

// addRegTestKey creates the key at path with the named DWORD values.
func addRegTestKey(t *testing.T, path string, values ...string) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	for _, v := range values {
		if err := k.SetDWordValue(v, 1); err != nil {
			t.Fatal(err)
		}
	}
}

// regTestNames returns the sorted subkey and value names of the key at path, which must exist.
func regTestNames(t *testing.T, path string) (subkeys, values []string) {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.READ)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer k.Close()
	if subkeys, err = k.ReadSubKeyNames(-1); err != nil {
		t.Fatal(err)
	}
	if values, err = k.ReadValueNames(-1); err != nil {
		t.Fatal(err)
	}
	slices.Sort(subkeys)
	slices.Sort(values)
	return subkeys, values
}

func TestRegReadCancelled(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	path := newRegTestKey(t)
	addRegTestKey(t, path+`\values`, "v1", "v2")
	addRegTestKey(t, path+`\subkeys\a`)
	addRegTestKey(t, path+`\subkeys\b`)
	v1 := "v1"
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		in   RegReadInput
	}{
		{"list values", RegReadInput{Key: `HKCU\` + path + `\values`}},
		{"named value", RegReadInput{Key: `HKCU\` + path + `\values`, Value: &v1}},
		{"only subkeys", RegReadInput{Key: `HKCU\` + path + `\subkeys`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The same input succeeds without the cancellation.
			if _, _, err := d.regRead(context.Background(), nil, tc.in); err != nil {
				t.Fatalf("not cancelled: %v", err)
			}
			if _, _, err := d.regRead(cancelled, nil, tc.in); !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want context.Canceled", err)
			}
		})
	}
	// Cancelled after the check before opening the key: the check after the listing reports it.
	t.Run("only subkeys, cancelled while listing", func(t *testing.T) {
		ctx := &cancelAfter{Context: context.Background(), left: 1}
		if _, _, err := d.regRead(ctx, nil, RegReadInput{Key: `HKCU\` + path + `\subkeys`}); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	})
}

func TestRegDeleteCancelled(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	path := newRegTestKey(t)
	addRegTestKey(t, path+`\leaf`, "v1", "v2")
	addRegTestKey(t, path+`\tree\a`)
	addRegTestKey(t, path+`\tree\b`)
	v1 := "v1"
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		in   RegDeleteInput
	}{
		{"value", RegDeleteInput{Key: `HKCU\` + path + `\leaf`, Value: &v1}},
		{"key", RegDeleteInput{Key: `HKCU\` + path + `\leaf`}},
		{"recursive", RegDeleteInput{Key: `HKCU\` + path + `\tree`, Recursive: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := d.regDelete(cancelled, nil, tc.in); !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want context.Canceled", err)
			}
			if _, values := regTestNames(t, path+`\leaf`); !slices.Equal(values, []string{"v1", "v2"}) {
				t.Errorf("values of leaf = %q, want v1 and v2", values)
			}
			if subkeys, _ := regTestNames(t, path+`\tree`); !slices.Equal(subkeys, []string{"a", "b"}) {
				t.Errorf("subkeys of tree = %q, want a and b", subkeys)
			}
		})
	}
}

// A recursive deletion cancelled partway keeps the named key and the subkeys it has not reached.
func TestRegDeleteCancelledPartway(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	path := newRegTestKey(t)
	const n = 6
	for i := range n {
		addRegTestKey(t, fmt.Sprintf(`%s\tree\k%d`, path, i))
	}
	in := RegDeleteInput{Key: `HKCU\` + path + `\tree`, Recursive: true}
	// regDelete and the named key take one check each, then every subkey takes one. The assertions
	// need only a cancellation somewhere among the subkeys, not the exact count.
	ctx := &cancelAfter{Context: context.Background(), left: 5}
	if _, _, err := d.regDelete(ctx, nil, in); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	subkeys, _ := regTestNames(t, path+`\tree`) // fails when the named key is gone
	if len(subkeys) == 0 || len(subkeys) == n {
		t.Errorf("%d of %d subkeys remain, want some deleted and some left", len(subkeys), n)
	}
	// The rest can be deleted by calling again.
	if _, _, err := d.regDelete(context.Background(), nil, in); err != nil {
		t.Fatal(err)
	}
	if subkeys, _ := regTestNames(t, path); len(subkeys) != 0 {
		t.Errorf("subkeys = %q, want none", subkeys)
	}
}
