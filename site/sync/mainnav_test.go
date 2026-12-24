package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// TestMainNavDropsGoneExtensions: an extension's docs listed in their section keep their place (with sync's text), docs
// listed in another section move to the end of theirs, a link to an extension that no longer exists is dropped, and
// other hand-written links stay.
func TestMainNavDropsGoneExtensions(t *testing.T) {
	root := t.TempDir()
	toc := `# New in PocketOne

- [Restore](/docs/features/restore)
- [AI in your app](/docs/extensions/agent)
- [AI](/docs/ai)
- [Hooks](/docs/hooks)

# Reference

- [WASM](/docs/wasm)
- [CLI](/docs/reference/cli)
`
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(tocFile)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, tocFile), []byte(toc), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &manifest{
		Extensions: []*extension{
			{Name: "llm", Title: "LLM"},
			{Name: "jsvm", Title: "JSVM"},
		},
		trees: []*docsTree{
			{Dir: "ext/llm", Name: "llm", section: "New in PocketOne", Title: "AI in your app", mount: "/docs/ai"},
			{Dir: "ext/jsvm/wasm", Name: "jsvm", section: "New in PocketOne", Title: "WASM", mount: "/docs/wasm"},
		},
	}
	out, err := mainNav(root, m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "/docs/extensions/agent") {
		t.Errorf("a removed extension's link survived:\n%s", out)
	}
	if strings.Count(out, "/docs/ai") != 1 || !strings.Contains(out, "- [Restore](/docs/features/restore)\n- [AI in your app](/docs/ai)\n- [Hooks]") {
		t.Errorf("llm's docs didn't keep their place in their section, once, with sync's text:\n%s", out)
	}
	if strings.Count(out, "/docs/wasm") != 1 || !strings.Contains(out, "- [Hooks](/docs/hooks)\n- [WASM](/docs/wasm)") {
		t.Errorf("wasm's docs, listed in another section, didn't move to the end of theirs:\n%s", out)
	}
	if !strings.Contains(out, "- [CLI](/docs/reference/cli)") || !strings.Contains(out, "- [Restore](/docs/features/restore)") {
		t.Errorf("hand-written links lost:\n%s", out)
	}
}

// TestIntoOtherNavs: the main nav may link a nav's landing page, but not a page partway down another nav.
func TestIntoOtherNavs(t *testing.T) {
	trees := []*docsTree{{Name: "pages", mount: "/docs/pages", nav: "- [Guide](/docs/pages/htmx)\n"}, {Name: "kv", mount: "/docs/kv"}}
	for nav, ok := range map[string]bool{
		"- [Pages](/docs/pages)\n- [KV](/docs/kv)\n- [Hooks](/docs/hooks)\n- [Extensions](/docs/extensions)": true,
		"- [htmx](/docs/pages/htmx)":                                      false,
		"- [Adding a type](/docs/types/adding)":                           false,
		"- [Adding a contract](/docs/contracts/adding)":                   false,
		"- [Writing an extension](/docs/writing-an-extension)":            false,
		"- [JS hooks](/docs/reference/javascript/hooks#on-record-create)": false,
	} {
		if got := intoOtherNavs(nav, trees) == nil; got != ok {
			t.Errorf("intoOtherNavs(%q) ok = %v, want %v", nav, got, ok)
		}
	}
}

// TestCheckMount: an extension's docs go under /docs, never where the site or sync already put pages.
func TestCheckMount(t *testing.T) {
	for p, ok := range map[string]bool{
		"/docs/bulk-mail":      true,
		"/docs/billing/stripe": true,
		"":                     false,
		"/docs":                false,
		"/ext/bulkmail/docs":   false,
		"/docs/Bulk_Mail":      false,
		"/docs/extensions/x":   false,
		"/docs/features/x":     false,
		"/docs/reference":      false,
	} {
		if got := checkMount(p) == ""; got != ok {
			t.Errorf("checkMount(%q) ok = %v, want %v", p, got, ok)
		}
	}
}

// TestTreesNest: a tree inside another's path is its child, linked in the parent's nav under its section and listed
// by the parent's docs-trees table, not in the main nav.
func TestTreesNest(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ext/pages/starters/docs/index.md", "---\ntitle: Starter kits\npath: /docs/starters\nsection: How-to guides\n---\n\n<!-- docs-trees -->\n")
	write("ext/pages/starters/docs/_private/toc.md", "# Kits\n")
	write("ext/pages/starters/minimal/docs/index.md", "---\ntitle: Minimal starter\nnav: Minimal\ndescription: One page.\npath: /docs/starters/minimal\nsection: Kits\n---\n")
	trees, problems := loadTrees(root)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	if len(trees) != 2 || trees[1].parent != trees[0] {
		t.Fatalf("the kit isn't inside the hub: %+v", trees)
	}
	rw := &rewriter{root: root, pages: map[string]string{}}
	addTreePages(trees, rw.pages)
	if err := treeNavs(root, trees, rw); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(trees[0].nav, "# Kits\n\n- [Minimal](/docs/starters/minimal)") {
		t.Errorf("the kit isn't in the hub's nav:\n%s", trees[0].nav)
	}
	files, err := treeFiles(root, trees, rw)
	if err != nil {
		t.Fatal(err)
	}
	if hub := files[mainDir+"/docs/starters/index.md"]; !strings.Contains(hub, "| [Minimal](/docs/starters/minimal) | One page. |") {
		t.Errorf("the hub doesn't list the kit:\n%s", hub)
	}
	out := map[string]string{}
	siteNavs(trees, out)
	if nav := out[path.Dir(tocFile)+"/toc-starters.md"]; !strings.Contains(nav, "- [Home](/docs/starters)") {
		t.Errorf("the hub's sidebar:\n%s", nav)
	}
}
