//go:build !darwin

package appbundle

import (
	"errors"
	"runtime"
)

// WriteAppIconICNS is only supported on macOS, where iconutil is available.
func WriteAppIconICNS(outPath string) error {
	return errors.New("appbundle: WriteAppIconICNS requires macOS iconutil (current GOOS=" + runtime.GOOS + ")")
}
