package update

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// semver holds a strict SemVer 2.0.0 version.
type semver struct {
	core      [3]string
	prereleas []string
	hasPre    bool
	build     string
	raw       string
}

func (s semver) canonicalString() string {
	var b strings.Builder
	b.WriteString(s.core[0] + "." + s.core[1] + "." + s.core[2])
	if s.hasPre {
		b.WriteString("-" + strings.Join(s.prereleas, "."))
	}
	return b.String()
}

func parseSemver(raw string) (semver, error) {
	var out semver
	out.raw = raw
	s := strings.TrimPrefix(raw, "v")
	if s == "" || strings.TrimSpace(s) != s {
		return out, fmt.Errorf("invalid semver %q", raw)
	}
	if strings.Count(s, "+") > 1 {
		return out, fmt.Errorf("multiple + build separators in %q", raw)
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		out.build = s[idx+1:]
		s = s[:idx]
		if err := validateIdentifiers(out.build, false); err != nil {
			return out, fmt.Errorf("invalid build metadata: %w", err)
		}
	}
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre := s[idx+1:]
		s = s[:idx]
		out.hasPre = true
		out.prereleas = strings.Split(pre, ".")
		if err := validateIdentifiers(pre, true); err != nil {
			return out, fmt.Errorf("invalid prerelease: %w", err)
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return out, fmt.Errorf("semver core must have MAJOR.MINOR.PATCH in %q", raw)
	}
	for i, p := range parts {
		if !isNumericIdent(p) || (len(p) > 1 && p[0] == '0') {
			return out, fmt.Errorf("numeric core part %q must be non-negative integer without leading zeros", p)
		}
		out.core[i] = p
	}
	return out, nil
}

func isNumericIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func validateIdentifiers(list string, prerelease bool) error {
	parts := strings.Split(list, ".")
	for _, p := range parts {
		if p == "" {
			return errors.New("empty identifier")
		}
		for i := 0; i < len(p); i++ {
			c := p[i]
			if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-' {
				continue
			}
			return fmt.Errorf("invalid character %q in identifier %q", c, p)
		}
		if prerelease && isNumericIdent(p) && len(p) > 1 && p[0] == '0' {
			return fmt.Errorf("numeric prerelease identifier %q has leading zero", p)
		}
	}
	return nil
}

func compareNumericString(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func compareSemver(a, b string) (int, error) {
	va, err := parseSemver(a)
	if err != nil {
		return 0, err
	}
	vb, err := parseSemver(b)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 3; i++ {
		if c := compareNumericString(va.core[i], vb.core[i]); c != 0 {
			return c, nil
		}
	}
	if va.hasPre != vb.hasPre {
		if va.hasPre {
			return -1, nil
		}
		return 1, nil
	}
	if !va.hasPre {
		return 0, nil
	}
	n := len(va.prereleas)
	if len(vb.prereleas) < n {
		n = len(vb.prereleas)
	}
	for i := 0; i < n; i++ {
		pa, pb := va.prereleas[i], vb.prereleas[i]
		if pa == pb {
			continue
		}
		na, nb := isNumericIdent(pa), isNumericIdent(pb)
		if na && nb {
			return compareNumericString(pa, pb), nil
		}
		if na != nb {
			if na {
				return -1, nil
			}
			return 1, nil
		}
		return strings.Compare(pa, pb), nil
	}
	if len(va.prereleas) < len(vb.prereleas) {
		return -1, nil
	}
	if len(va.prereleas) > len(vb.prereleas) {
		return 1, nil
	}
	return 0, nil
}

func compareNumericVersions(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for len(pa) < 3 {
		pa = append(pa, "0")
	}
	for len(pb) < 3 {
		pb = append(pb, "0")
	}
	for i := 0; i < 3; i++ {
		na, _ := strconv.Atoi(pa[i])
		nb, _ := strconv.Atoi(pb[i])
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return 0
}
