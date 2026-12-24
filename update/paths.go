package update

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func resolveSymlinks(p string) (string, error) { return filepath.EvalSymlinks(p) }

// enclosingAppBundle walks up from exe to find an enclosing *.app directory
// only when exe lies inside Contents/MacOS (never treats arbitrary parent as app).
func enclosingAppBundle(exe string) string {
	dir := filepath.Dir(exe)
	if filepath.Base(dir) != "MacOS" || filepath.Base(filepath.Dir(dir)) != "Contents" {
		return ""
	}
	app := filepath.Dir(filepath.Dir(dir))
	if strings.EqualFold(filepath.Ext(app), ".app") {
		return app
	}
	return ""
}

func resolveBundleIDFromExe(exe string) string {
	realExe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		realExe = exe
	}
	app := enclosingAppBundle(realExe)
	if app == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`<key>\s*CFBundleIdentifier\s*</key>\s*<string>([^<]+)</string>`)
	m := re.FindSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}
