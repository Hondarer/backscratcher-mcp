//go:build !windows

package tools

import (
	"io/fs"
	"syscall"
)

// duStatOf reads the device, inode, link count and blocks of info.
func duStatOf(info fs.FileInfo) duStat {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return duStat{}
	}
	return duStat{ok: true, dev: uint64(st.Dev), ino: uint64(st.Ino), nlink: uint64(st.Nlink), blocks: int64(st.Blocks)}
}
