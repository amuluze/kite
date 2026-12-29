package media

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/amuluze/kite/ui"
)

func withKey(n *ui.Node, key string) *ui.Node {
	if n != nil && key != "" {
		n.Key(key)
	}
	return n
}

func childKey(prefix, suffix string) string {
	if prefix == "" {
		return ""
	}
	return prefix + "-" + suffix
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit = 1024.0
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v := float64(n)
	i := 0
	for v >= unit && i < len(units)-1 {
		v /= unit
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

func initialsFor(name string) string {
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return "?"
	}
	var out []rune
	for _, field := range fields {
		r := []rune(field)
		if len(r) == 0 {
			continue
		}
		out = append(out, unicode.ToUpper(r[0]))
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}
