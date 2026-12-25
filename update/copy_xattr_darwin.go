//go:build darwin

package update

import (
	"bytes"
	"strings"
	"syscall"
	"unsafe"
)

// copyCodeSigXattrs preserves only Apple's code-signature extended attributes
// (com.apple.cs.*), which codesign uses to store detached signatures for
// non-Mach-O subcomponents such as scripts. Other xattrs (quarantine, DLP
// metadata) are deliberately not propagated to staged bundles.
func copyCodeSigXattrs(src, dst string) error {
	srcPtr, err := syscall.BytePtrFromString(src)
	if err != nil {
		return err
	}
	dstPtr, err := syscall.BytePtrFromString(dst)
	if err != nil {
		return err
	}
	n, _, errno := syscall.Syscall6(syscall.SYS_LISTXATTR, uintptr(unsafe.Pointer(srcPtr)), 0, 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	if n == 0 {
		return nil
	}
	buf := make([]byte, n)
	r, _, errno := syscall.Syscall6(syscall.SYS_LISTXATTR, uintptr(unsafe.Pointer(srcPtr)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	for _, name := range bytes.Split(buf[:r], []byte{0}) {
		if len(name) == 0 {
			continue
		}
		nameStr := string(name)
		if !strings.HasPrefix(nameStr, "com.apple.cs.") {
			continue
		}
		namePtr, err := syscall.BytePtrFromString(nameStr)
		if err != nil {
			return err
		}
		sz, _, errno := syscall.Syscall6(syscall.SYS_GETXATTR, uintptr(unsafe.Pointer(srcPtr)), uintptr(unsafe.Pointer(namePtr)), 0, 0, 0, 0)
		if errno != 0 {
			return errno
		}
		val := make([]byte, sz)
		var valPtr unsafe.Pointer
		if len(val) > 0 {
			valPtr = unsafe.Pointer(&val[0])
		}
		got, _, errno := syscall.Syscall6(syscall.SYS_GETXATTR, uintptr(unsafe.Pointer(srcPtr)), uintptr(unsafe.Pointer(namePtr)), uintptr(valPtr), uintptr(len(val)), 0, 0)
		if errno != 0 {
			return errno
		}
		val = val[:got]
		valPtr = unsafe.Pointer(nil)
		if len(val) > 0 {
			valPtr = unsafe.Pointer(&val[0])
		}
		_, _, errno = syscall.Syscall6(syscall.SYS_SETXATTR, uintptr(unsafe.Pointer(dstPtr)), uintptr(unsafe.Pointer(namePtr)), uintptr(valPtr), uintptr(len(val)), 0, 0)
		if errno != 0 {
			return errno
		}
	}
	return nil
}
