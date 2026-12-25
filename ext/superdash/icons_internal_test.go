package superdash

import (
	"strings"
	"testing"
)

func TestIconStore(t *testing.T) {
	t.Parallel()
	if inside, ok := icon("database"); !ok || !strings.HasPrefix(inside, "<") || strings.Contains(inside, "<svg") {
		t.Errorf("database: %v %q", ok, inside)
	}
	for _, name := range []string{"", "nope", "database ", "a-arrow-dow", "zzz"} {
		if _, ok := icon(name); ok {
			t.Errorf("there's an icon called %q", name)
		}
	}
	found, total := findIcons("arrow up", 3)
	if len(found) != 3 || total < 10 {
		t.Errorf("found %d of %d", len(found), total)
	}
	for _, i := range found {
		if !strings.Contains(i.Name, "arrow") || !strings.Contains(i.Name, "up") {
			t.Errorf("found %q", i.Name)
		}
	}
	if _, total := findIcons("", 0); total != len(iconLines()) || total < 1000 {
		t.Errorf("%d icons in all", total)
	}
	// the folder lists nothing, so nothing that walks the site reads every icon
	if list, err := (iconFiles{}).Open("."); err != nil {
		t.Error(err)
	} else if stat, _ := list.Stat(); !stat.IsDir() {
		t.Error("the icons' folder isn't one")
	}
}

func TestOnColor(t *testing.T) {
	t.Parallel()
	for color, want := range map[string]string{"": "#fff", "#1055c9": "#fff", "#000": "#fff", "#fff": "#000", "#FFD400": "#000", "#22c55e": "#000", "#e11d48": "#fff", "red": "#fff"} {
		if got := onColor(color); got != want {
			t.Errorf("on %q: %s, want %s", color, got, want)
		}
	}
}
