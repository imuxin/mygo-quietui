package settings

import (
	"testing"
)

func TestDesktopBindings(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range bindings {
		if seen[b.label] {
			t.Errorf("duplicate action %s", b.label)
		}
		seen[b.label] = true
		if _, err := shortcut(b.shortcut); err != nil {
			t.Errorf("%s %q: %v", b.label, b.shortcut, err)
		}
	}
}
