package searchtypesv1

import "testing"

func TestHitLabel(t *testing.T) {
	for _, c := range []struct {
		h    Hit
		want string
	}{
		{Hit{ID: "install.md"}, "install.md"},
		{Hit{ID: "install.md", Heading: "macOS"}, "install.md › macOS"},
		{Hit{ID: "abc123", Title: "Install guide", Heading: "macOS"}, "Install guide › macOS"},
	} {
		if got := c.h.Label(); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.h, got, c.want)
		}
	}
}
