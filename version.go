package kite

import (
	"runtime/debug"
	"strings"
)

// Version is the application version. It can be set at link time with
// -ldflags "-X github.com/amuluze/kite.Version=..."; when empty, ResolveVersion
// falls back to the module version recorded by the Go toolchain.
var Version = ""

// ResolveVersion returns a non-empty Version override first, then the main
// module version from debug.ReadBuildInfo (ignoring "(devel)"), and finally
// "dev" for local unversioned builds.
func ResolveVersion() string {
	bi, _ := debug.ReadBuildInfo()
	return resolveVersion(Version, bi)
}

func resolveVersion(override string, bi *debug.BuildInfo) string {
	if s := strings.TrimSpace(override); s != "" {
		return s
	}
	if bi != nil {
		if v := strings.TrimSpace(bi.Main.Version); v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
