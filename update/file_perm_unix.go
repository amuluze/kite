//go:build !windows

package update

import (
	"os"
	"syscall"
)

func fileOwnedByCurrentUser(st os.FileInfo) bool {
	sys, ok := st.Sys().(*syscall.Stat_t)
	return ok && sys.Uid == uint32(os.Geteuid())
}

func hasExactPerm(st os.FileInfo, perm os.FileMode) bool {
	return st.Mode().Perm() == perm
}
