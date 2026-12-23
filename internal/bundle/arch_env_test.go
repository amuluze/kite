package bundle

import "testing"

func TestBuildArchEnvOverridesTargetAndCGO(t *testing.T) {
	in := []string{"PATH=/usr/bin", "CGO_ENABLED=1", "GOOS=linux", "GOARCH=386", "GOWORK=off"}
	got := buildArchEnv(in, "arm64")
	m := map[string]string{}
	for _, kv := range got {
		for i := 0; i < len(kv); i++ {
			if kv[i] == '=' {
				m[kv[:i]] = kv[i+1:]
				break
			}
		}
	}
	if m["GOOS"] != "darwin" || m["GOARCH"] != "arm64" || m["CGO_ENABLED"] != "0" {
		t.Fatalf("buildArchEnv target/cgo mismatch: %v", m)
	}
	if m["PATH"] != "/usr/bin" || m["GOWORK"] != "off" {
		t.Fatalf("buildArchEnv dropped unrelated env: %v", m)
	}
	count := 0
	for _, kv := range got {
		if len(kv) >= 7 && kv[:7] == "GOARCH=" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("GOARCH appeared %d times, want exactly once: %v", count, got)
	}
}

func TestLipoVerifyArchArgsPutsInputBeforeCommand(t *testing.T) {
	args := lipoVerifyArchArgs("/tmp/Uni.app/Contents/MacOS/Uni", "arm64")
	if len(args) != 3 || args[0] != "/tmp/Uni.app/Contents/MacOS/Uni" || args[1] != "-verify_arch" || args[2] != "arm64" {
		t.Fatalf("lipoVerifyArchArgs = %q, want [<input> -verify_arch arm64]", args)
	}
}
