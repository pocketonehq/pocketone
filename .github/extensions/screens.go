package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	pbEventName = regexp.MustCompile(`pbEvent:\s*"([^"]+)"`)
	// a listener's event name, or a selector on the attribute the dashboard puts the name in
	screenUse = regexp.MustCompile("[\"'`](?:un)?mount:([A-Za-z0-9_]+)[\"'`]|data-pb[~|^$*]?=\\\\?[\"']?([A-Za-z0-9_]+)")
)

// dashboardLink is Superdash's link in PocketBase's dashboard, for a browser that switched to it.
const dashboardLink = "ext/superdash/stock/main.js"

// checkScreens: an extension adds to its own pages, never to PocketBase's (docs/extensions.md, Dashboard pages). A
// PocketBase screen fires mount:<name> and unmount:<name> for each pbEvent in ui/src, and its element has data-pb=<name>;
// no script in ext/ names one, except the link to Superdash (dashboardLink). A name a script puts together as it runs isn't seen.
func checkScreens() []string {
	screens := map[string]bool{}
	err := scanFiles("ui/src", func(_, src string) {
		for _, m := range pbEventName.FindAllStringSubmatch(src, -1) {
			screens[m[1]] = true
		}
	})
	if err != nil {
		return []string{err.Error()}
	}
	if len(screens) == 0 {
		return []string{"ui/src: no pbEvent names found; PocketBase changed how it names its screens, so update .github/extensions/screens.go"}
	}
	var problems []string
	err = scanFiles("ext", func(path, src string) {
		if path == dashboardLink {
			return
		}
		for _, m := range screenUse.FindAllStringSubmatch(src, -1) {
			if name := m[1] + m[2]; screens[name] {
				problems = append(problems, fmt.Sprintf("%s: adds to PocketBase's screen %q; show it on a page of the extension's own (docs/extensions.md, Dashboard pages)", path, name))
			}
		}
	})
	if err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}

// scanFiles calls f with each script under dir (.js, .mjs, .ts, .html), installed packages and type declarations aside.
func scanFiles(dir string, f func(path, src string)) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".js", ".mjs", ".ts", ".html":
		default:
			return nil
		}
		if strings.HasSuffix(path, ".d.ts") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f(filepath.ToSlash(path), string(src))
		return nil
	})
}
