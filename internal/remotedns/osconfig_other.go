//go:build !windows && !linux

package remotedns

import (
	"context"
	"fmt"
	"net/netip"
	"runtime"
)

func configureResolver(context.Context, netip.Addr, func(string)) (func(), []string, error) {
	return nil, nil, fmt.Errorf("--remote-dns-configure is supported on Windows and Linux targets only (this is %s)", runtime.GOOS)
}
