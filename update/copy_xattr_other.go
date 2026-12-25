//go:build !darwin

package update

func copyCodeSigXattrs(src, dst string) error { return nil }
