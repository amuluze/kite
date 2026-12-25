//go:build darwin && !ios

package macos

import "testing"

func TestNotificationRequestIdentifierRandomAndNonEmpty(t *testing.T) {
	seen := make(map[string]struct{}, 128)
	for range 128 {
		id := newNotificationRequestIdentifier()
		if id == "" {
			t.Fatal("notification request identifier must not be empty")
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate notification request identifier %q", id)
		}
		seen[id] = struct{}{}
	}
}
