package wire

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHashFileContext(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	data := []byte("hello world\n")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	want := hex.EncodeToString(sum[:])
	if size, got, err := HashFile(p); err != nil || size != int64(len(data)) || got != want {
		t.Errorf("HashFile = %d, %s, %v", size, got, err)
	}
	if _, got, err := HashFileContext(t.Context(), p); err != nil || got != want {
		t.Errorf("HashFileContext = %s, %v", got, err)
	}
	// A cancelled context stops the read with its error, not with a hash of part of the file.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, got, err := HashFileContext(ctx, p); !errors.Is(err, context.Canceled) || got != "" {
		t.Errorf("cancelled: %q, %v", got, err)
	}
}
