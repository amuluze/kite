//go:build windows

package update

import "os"

func fileOwnedByCurrentUser(st os.FileInfo) bool { return true }

func hasExactPerm(st os.FileInfo, perm os.FileMode) bool { return true }
