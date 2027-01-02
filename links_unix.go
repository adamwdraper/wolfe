//go:build !windows

package main

import (
	"io/fs"
	"os"
	"syscall"
)

func singleLink(_ *os.Root, _ string, info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 1
}
