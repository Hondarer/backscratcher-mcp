//go:build linux

package remotedns

import (
	"bytes"
	"context"
	"debug/elf"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

//go:embed assets/preload.c
var source []byte

// loaderGlobs locate the dynamic loaders that tell the C library of this host. Tests replace them.
var (
	muslLoaders  = []string{"/lib/ld-musl-*.so.1", "/usr/lib/ld-musl-*.so.1"}
	glibcLoaders = []string{"/lib64/ld-linux-*.so.*", "/lib/ld-linux-*.so.*", "/lib/*-linux-gnu/ld-linux-*.so.*", "/usr/lib/*-linux-gnu/ld-linux-*.so.*", "/usr/lib64/ld-linux-*.so.*"}
)

func anyMatch(globs []string) bool {
	for _, g := range globs {
		if m, _ := filepath.Glob(g); len(m) > 0 {
			return true
		}
	}
	return false
}

// errMusl is the reason on a host whose C library is musl: the adapter is built for glibc, and a
// glibc library preloaded into a musl program fails to load.
var errMusl = fmt.Errorf("this host uses musl libc and the remote DNS adapter needs glibc")

func prepare(ctx context.Context, dir, library string) (string, error) {
	if anyMatch(muslLoaders) && !anyMatch(glibcLoaders) {
		return "", errMusl
	}
	if library != "" {
		p, err := filepath.Abs(library)
		if err != nil {
			return "", err
		}
		// Copy the supplied adapter so session cleanup never removes the original.
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		if err := validateLibrary(b); err != nil {
			return "", err
		}
		dest := filepath.Join(dir, "libbackscratcher_dns.so")
		return dest, os.WriteFile(dest, b, 0700)
	}
	src := filepath.Join(dir, "preload.c")
	dest := filepath.Join(dir, "libbackscratcher_dns.so")
	if err := os.WriteFile(src, source, 0600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd, err := proc.Command(ctx, proc.Spec{Argv: []string{"cc", "-Wall", "-Wextra", "-Werror", "-O2", "-fPIC", "-shared", "-o", dest, src, "-ldl", "-pthread"}}, "sh")
	if err != nil {
		return "", fmt.Errorf("remote DNS adapter: %w; install cc and glibc headers or use --remote-dns-library", err)
	}
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("remote DNS adapter: %w (%s); install cc and glibc headers or use --remote-dns-library", err, strings.TrimSpace(string(b)))
	}
	return dest, os.Chmod(dest, 0700)
}

// adapterMarker is the symbol of the adapter version this target speaks to. v2 added the fallback to
// the target's own getaddrinfo (BACKSCRATCHER_DNS_FALLBACK), and v3 traces a lookup before it is sent
// and ignores an empty BACKSCRATCHER_DNS_TRACE. An adapter without the current marker, such as one
// built from an older preload.c, is refused rather than loaded with the wrong behavior.
const adapterMarker = "backscratcher_dns_adapter_v3"

// Reject incompatible adapter versions and architectures before injection.
func validateLibrary(b []byte) error {
	f, err := elf.NewFile(bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("remote DNS library: %w", err)
	}
	defer f.Close()
	machine := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[runtime.GOARCH]
	if f.Type != elf.ET_DYN || f.Machine != machine || f.Class != elf.ELFCLASS64 {
		return fmt.Errorf("remote DNS library does not match Linux/%s shared-library ABI", runtime.GOARCH)
	}
	symbols, err := f.DynamicSymbols()
	if err != nil {
		return fmt.Errorf("remote DNS library symbols: %w", err)
	}
	hook, marker := false, false
	for _, s := range symbols {
		if s.Section == elf.SHN_UNDEF {
			continue
		}
		if s.Name == "getaddrinfo" {
			hook = true
		}
		if s.Name == adapterMarker {
			marker = true
		}
	}
	if !hook || !marker {
		return fmt.Errorf("remote DNS library must be built from internal/remotedns/assets/preload.c of this version (adapter v3)")
	}
	return nil
}
