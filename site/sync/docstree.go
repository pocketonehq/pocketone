package main

// Docs trees: the one way a folder in the repo puts pages on pocketone.dev. Any folder that docsTreeGlobs matches may
// have a docs/ folder of Pages pages; sync copies it into the site's own docs, wherever its index.md says. Extensions,
// the starter kits, the example apps and their hubs all work the same way:
//
//	<folder>/docs/                 copied to the site at the `path:` its index.md names: docs/htmx.md is <path>/htmx
//	<folder>/docs/index.md         the landing page, <path>. Its front matter:
//	                                 path: /docs/<where>    where the folder goes (required; see checkMount)
//	                                 section: <heading>     the nav heading that links it (required): a `# Heading` of
//	                                                        the nav of the docs tree whose path holds this one, or of
//	                                                        the main nav (_private/toc.md) for a tree at the top
//	                                 nav: <text>            the link's text, when it isn't the page's title
//	<folder>/docs/_private/toc.md  optional: its own nav, the sidebar on its pages in place of the main nav. A tree with
//	                               trees inside its path needs one: they're linked in it. One that links no pages fails.
//	any other page's `section:`    also lists that page in the main nav's section, in a tree without a nav; `nav:` is
//	                               the link's text when it isn't the page's title. Every page shows one sidebar, which
//	                               lists it: the main nav never links partway down another nav (intoOtherNavs)
//	<!-- docs-trees -->            in a landing page, replaced by a table of the trees inside its path (title and
//	                               description), such as the Starter kits page's list of kits
//
// The site stands alone: these are /docs pages like any other, and nothing in the site links into the repo's folders.
// Pages link to each other, and to other trees' pages, with relative links to the files (as on GitHub), which sync
// turns into site URLs; so moving a tree is a change to `path:` alone. Old URLs aren't redirected. The pages are
// templates (EJS runs, so a code sample writes "<%%" for a literal "<%"); sync adds `source:` to each Markdown page
// (the "Edit this page" link). A relative link to a file that doesn't exist fails the sync, and so does a `+` file
// (the site owns layouts, config, middleware and API routes).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// docsTreeGlobs are the folders (repo paths, filepath.Match patterns) whose docs/ folder is a docs tree.
var docsTreeGlobs = []string{
	"ext/*",                // an extension's end-user docs (its README is its technical reference, /docs/extensions/<name>)
	"ext/pages/starters",   // the Starter kits hub
	"ext/pages/starters/*", // a page per starter kit
	"examples/*",           // a page per example app; the Example apps hub is examples/pocketone/docs, inside a
	//                         PocketOne-owned folder so the core audit doesn't count it as a core change
}

// docsDir is the folder of a docs tree, in its folder (ext/<name>/docs).
const docsDir = "docs"

// siteToc is a docs tree's nav file, relative to its docs/; sync reads it and doesn't copy it.
const siteToc = "_private/toc.md"

// treesMarker in a landing page becomes a table of the trees inside its path.
const treesMarker = "<!-- docs-trees -->"

// docsTree is one folder's docs/, copied into the site.
type docsTree struct {
	Dir         string      // the repo folder that holds docs/ (ext/billing)
	Name        string      // its folder name: its nav is (main)/_private/toc-<name>.md, and site-navs.js names it
	Title, Desc string      // its landing page's `title` (or `nav`) and `description`
	mount       string      // `path:`, where it goes in the site
	section     string      // `section:`, the heading that links it
	files       []string    // every file under docs/, relative to it
	links       []navLink   // other pages that set `section:`: linked in the main nav
	parent      *docsTree   // the tree whose path holds this one, if any
	children    []*docsTree // the trees whose path this one holds, by path
	nav         string      // its own nav, links pointed at the site and children merged in ("" without one)
}

func (t *docsTree) src(rel string) string { return t.Dir + "/" + docsDir + "/" + rel }

// url is the site URL of a page in the tree, given its place in it ("" is the landing page).
func (t *docsTree) url(u string) string {
	if u == "" {
		return t.mount
	}
	return t.mount + "/" + u
}

// loadTrees finds every docs tree, with what's wrong with them.
func loadTrees(root string) ([]*docsTree, []string) {
	var trees []*docsTree
	var problems []string
	seen := map[string]bool{}
	for _, g := range docsTreeGlobs {
		dirs, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(g)))
		for _, full := range dirs {
			rel, _ := filepath.Rel(root, full)
			rel = filepath.ToSlash(rel)
			if seen[rel] {
				continue
			}
			seen[rel] = true
			if st, err := os.Stat(filepath.Join(full, docsDir)); err != nil || !st.IsDir() {
				continue
			}
			t, bad := loadTree(root, rel)
			problems = append(problems, bad...)
			trees = append(trees, t)
		}
	}
	sort.Slice(trees, func(i, j int) bool { return trees[i].Dir < trees[j].Dir })
	names, mounts := map[string]string{}, map[string]string{}
	for _, t := range trees {
		if other, ok := names[t.Name]; ok {
			problems = append(problems, fmt.Sprintf("%s and %s both have docs named %q (their folder name): rename one", other, t.Dir, t.Name))
		}
		names[t.Name] = t.Dir
		if t.mount == "" {
			continue
		}
		if other, ok := mounts[t.mount]; ok {
			problems = append(problems, fmt.Sprintf("%s/%s and %s/%s both have `path: %s`", other, docsDir, t.Dir, docsDir, t.mount))
		}
		mounts[t.mount] = t.Dir
	}
	// each tree's parent: the deepest other tree whose path holds it
	for _, t := range trees {
		for _, o := range trees {
			if o != t && o.mount != "" && strings.HasPrefix(t.mount, o.mount+"/") && (t.parent == nil || len(o.mount) > len(t.parent.mount)) {
				t.parent = o
			}
		}
		if t.parent != nil {
			t.parent.children = append(t.parent.children, t)
		}
	}
	for _, t := range trees {
		sort.Slice(t.children, func(i, j int) bool { return t.children[i].mount < t.children[j].mount })
	}
	return trees, problems
}

// loadTree lists one folder's docs/ and reads its landing page's front matter.
func loadTree(root, dir string) (*docsTree, []string) {
	t := &docsTree{Dir: dir, Name: path.Base(dir)}
	var problems []string
	landing := false
	base := filepath.Join(root, filepath.FromSlash(dir), docsDir)
	_ = filepath.WalkDir(base, func(full string, d fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, err.Error())
			return nil
		}
		rel, _ := filepath.Rel(base, full)
		rel = filepath.ToSlash(rel)
		n := d.Name()
		if d.IsDir() || n == ".DS_Store" {
			return nil
		}
		where := t.src(rel)
		switch {
		case strings.HasPrefix(n, "+"):
			problems = append(problems, where+": docs are content only (no + files); the pocketone.dev site owns layouts, config, middleware and API routes")
		case rel == "index.md":
			landing = true
			fm := readFrontFile(full)
			t.mount, t.section, t.Desc = fm["path"], fm["section"], fm["description"]
			if t.Title = fm["nav"]; t.Title == "" {
				t.Title = fm["title"]
			}
			if t.section == "" {
				problems = append(problems, where+": needs `section:` in its front matter (the nav heading that links it, such as Database)")
			}
			if err := checkMount(t.mount); err != "" {
				problems = append(problems, where+": "+err)
			}
		case strings.HasSuffix(n, ".md") && !strings.HasPrefix(rel, "_private/"):
			fm := readFrontFile(full)
			if fm["path"] != "" {
				problems = append(problems, where+": only docs/index.md sets `path:` (where the whole folder goes)")
			}
			// any other page may also be listed in the main nav (a guide under How-to guides): front matter `section:`
			if fm["section"] != "" {
				title := fm["nav"]
				if title == "" {
					title = fm["title"]
				}
				// the page's place in the tree for now: t.mount may not be known yet
				t.links = append(t.links, navLink{Section: fm["section"], Title: title, URL: strings.TrimSuffix(strings.TrimSuffix(rel, ".md"), "/index"), From: dir})
			}
		}
		t.files = append(t.files, rel)
		return nil
	})
	sort.Strings(t.files)
	if !landing {
		problems = append(problems, dir+"/"+docsDir+": needs index.md (the landing page, with `path:` and `section:` in its front matter)")
	}
	for i := range t.links {
		t.links[i].URL = t.url(t.links[i].URL)
	}
	return t, problems
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func readFrontFile(full string) map[string]string {
	raw, err := os.ReadFile(full)
	if err != nil {
		return nil
	}
	return readFront(string(raw))
}

// mountReserved are the parts of /docs that the site or sync already own: a docs tree can't go there.
var mountReserved = []string{"/docs/extensions", "/docs/contracts", "/docs/reference", "/docs/rest", "/docs/features",
	"/docs/plugins", "/docs/screenshots", "/docs/guides"}

var mountRe = regexp.MustCompile(`^/docs(/[a-z0-9][a-z0-9-]*)+$`)

// checkMount says what's wrong with a docs index's `path:`, or "".
func checkMount(p string) string {
	switch {
	case p == "":
		return "needs `path:` in its front matter (where in the site the docs go, such as /docs/bulk-mail)"
	case !mountRe.MatchString(p):
		return "`path: " + p + "` must be a /docs/... path of lowercase words and dashes, such as /docs/bulk-mail"
	case underAny(p, mountReserved):
		return "`path: " + p + "` is in a part of the site that isn't for docs trees (" + strings.Join(mountReserved, ", ") + ")"
	}
	return ""
}

// mountDir is the site folder a docs tree is copied to.
func mountDir(mount string) string { return mainDir + mount }

// pageURL maps a file in a docs tree (relative to docs/) to its URL, or "" for a file that isn't a page.
func (t *docsTree) pageURL(rel string) string {
	if !strings.HasSuffix(rel, ".md") && !strings.HasSuffix(rel, ".ejs") || strings.HasPrefix(rel, "_private/") || strings.Contains(rel, "/_private/") {
		return ""
	}
	u := strings.TrimSuffix(strings.TrimSuffix(rel, ".md"), ".ejs")
	u = strings.TrimSuffix(strings.TrimSuffix(u, "index"), "/")
	return t.url(u)
}

// addTreePages adds every docs tree's pages and files to pages (repo path -> site URL), so links from anywhere
// (READMEs included) reach them.
func addTreePages(trees []*docsTree, pages map[string]string) {
	for _, t := range trees {
		for _, rel := range t.files {
			src := t.src(rel)
			if u := t.pageURL(rel); u != "" {
				pages[src] = u
				if d, f := path.Split(src); strings.HasPrefix(f, "index.") {
					pages[strings.TrimSuffix(d, "/")] = u
				}
			} else if !strings.Contains(rel, "_private/") {
				pages[src] = t.url(rel) // a file served next to the pages (images)
			}
		}
	}
}

// treeFiles returns the generated files of every docs tree: repo path -> content.
func treeFiles(root string, trees []*docsTree, rw *rewriter) (map[string]string, error) {
	out := map[string]string{}
	from := map[string]string{} // site file -> the docs file copied there
	var broken []string
	for _, t := range trees {
		for _, rel := range t.files {
			if rel == siteToc {
				continue
			}
			src := t.src(rel)
			raw, err := os.ReadFile(filepath.Join(root, src))
			if err != nil {
				return nil, err
			}
			dst := mountDir(t.mount) + "/" + rel
			if other, ok := from[dst]; ok {
				return nil, fmt.Errorf("%s and %s both go to %s: change one docs folder's `path:`", other, src, dst)
			}
			from[dst] = src
			if have, err := os.ReadFile(filepath.Join(root, dst)); err == nil && !strings.Contains(string(have), generatedPrefix) && isPage(dst) {
				return nil, fmt.Errorf("%s: %s is a hand-written page; change %s/%s/index.md's `path:`", src, dst, t.Dir, docsDir)
			}
			if strings.HasSuffix(rel, ".md") && !strings.Contains(rel, "_private/") {
				content := string(raw)
				if rel == "index.md" {
					content = strings.Replace(content, treesMarker, treesTable(t), 1)
				}
				body, bad := rw.sitePage(src, content)
				broken = append(broken, bad...)
				out[dst] = withSource(body, src)
				continue
			}
			out[dst] = string(raw) // templates, partials and files (images) as they are
		}
	}
	if len(broken) > 0 {
		sort.Strings(broken)
		return nil, fmt.Errorf("broken links in docs:\n  %s", strings.Join(broken, "\n  "))
	}
	return out, nil
}

// treesTable lists the trees inside a tree's path, for its landing page's treesMarker.
func treesTable(t *docsTree) string {
	if len(t.children) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("| Name | What it is |\n|---|---|\n")
	for _, c := range t.children {
		fmt.Fprintf(&b, "| [%s](%s) | %s |\n", c.Title, c.mount, cell(c.Desc))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// sitePage points a pages-native Markdown file's relative links at site URLs (no EJS escaping: it's a template), and
// lists the relative links that reach no file.
func (r *rewriter) sitePage(src, content string) (string, []string) {
	var broken []string
	target := func(t string, image bool) string {
		if t == "" || strings.HasPrefix(t, "#") || strings.Contains(t, "://") || strings.HasPrefix(t, "mailto:") || strings.HasPrefix(t, "/") || strings.Contains(t, "<%") {
			return t
		}
		clean := t
		if i := strings.Index(clean, "#"); i >= 0 {
			clean = clean[:i]
		}
		p := path.Clean(path.Join(path.Dir(src), clean))
		if _, ok := r.pages[p]; !ok {
			if _, err := os.Stat(filepath.Join(r.root, p)); err != nil {
				broken = append(broken, fmt.Sprintf("%s: %s", src, t))
				return t
			}
		}
		return r.target(src, t, image)
	}
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	fence := false
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		if m := refRe.FindStringSubmatch(l); m != nil {
			lines[i] = m[1] + target(m[2], false) + m[3]
			continue
		}
		lines[i] = r.outsideCode(l, func(s string) string {
			return inlineRe.ReplaceAllStringFunc(s, func(match string) string {
				p := inlineRe.FindStringSubmatch(match)
				return p[1] + "[" + p[2] + "](" + target(p[3], p[1] == "!") + p[4] + ")"
			})
		})
	}
	return strings.Join(lines, "\n"), broken
}

var frontEndRe = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)

// withSource adds `source: <src>` to a page's front matter (the "Edit this page" link) and the generated-file note.
func withSource(body, src string) string {
	q := `"` + strings.ReplaceAll(src, `"`, `\"`) + `"`
	if fm := frontEndRe.FindString(body); fm != "" {
		return fm[:len(fm)-4] + "source: " + q + "\n---\n" + generatedNote(src) + body[len(fm):]
	}
	return "---\nsource: " + q + "\n---\n" + generatedNote(src) + body
}

// renderToc is a docs tree's nav (its _private/toc.md) with its links pointed at site URLs.
func renderToc(root string, t *docsTree, rw *rewriter) (string, error) {
	src := t.src(siteToc)
	raw, err := os.ReadFile(filepath.Join(root, src))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	var broken []string
	for _, l := range strings.Split(string(raw), "\n") {
		if m := h1Re.FindStringSubmatch(l); m != nil {
			fmt.Fprintf(&b, "\n# %s\n\n", m[1])
			continue
		}
		if m := tocLinkRe.FindStringSubmatch(l); m != nil {
			u := m[2]
			if !strings.Contains(u, "://") && !strings.HasPrefix(u, "/") {
				frag := ""
				if i := strings.Index(u, "#"); i >= 0 {
					u, frag = u[:i], u[i:]
				}
				site, ok := rw.pages[path.Clean(path.Join(path.Dir(src), u))]
				if !ok {
					broken = append(broken, src+": "+m[2])
					continue
				}
				u = site + frag
			}
			fmt.Fprintf(&b, "- [%s](%s)\n", m[1], u)
		}
	}
	if len(broken) > 0 {
		return "", fmt.Errorf("broken links in docs navs:\n  %s", strings.Join(broken, "\n  "))
	}
	return b.String(), nil
}

// treeNavs renders every docs tree's own nav, with the trees inside its path linked under the headings their
// `section:` names. A tree with trees inside it and no nav of its own fails.
func treeNavs(root string, trees []*docsTree, rw *rewriter) error {
	var problems []string
	for _, t := range trees {
		if !contains(t.files, siteToc) {
			for _, c := range t.children {
				problems = append(problems, fmt.Sprintf("%s/%s (%s) is inside %s's path: %s/%s/%s needs a `# %s` heading to link it", c.Dir, docsDir, c.mount, t.mount, t.Dir, docsDir, siteToc, c.section))
			}
			continue
		}
		nav, err := renderToc(root, t, rw)
		if err != nil {
			return err
		}
		docs := map[string][]navLink{}
		owned := map[string]bool{}
		for _, c := range t.children {
			docs[c.section] = append(docs[c.section], navLink{Section: c.section, Title: c.Title, URL: c.mount, From: c.Dir})
			owned[c.mount] = true
		}
		if t.nav, err = mergeNav(nav, t.src(siteToc), docs, owned, nil); err != nil {
			problems = append(problems, err.Error())
		} else if !strings.Contains(t.nav, "- [") {
			problems = append(problems, t.src(siteToc)+" links no pages: a tree with one page shows the main nav, so delete it")
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// siteNavsOut is where each docs tree sits and which have a nav of their own. Sync reads it back to find the copies a
// tree left behind when its `path:` changed.
const siteNavsOut = "site/pb_pages/_private/site-navs.js"

const siteNavsHead = "// Generated by site/sync: where each docs tree (<folder>/docs) sits in the site (its index.md's `path:`), and\n" +
	"// whether it has a nav of its own ((main)/_private/toc-<name>.md, a group in the docs sidebar).\nmodule.exports = "

// docsMount is a docs tree in site-navs.js.
type docsMount struct {
	Path string `json:"path"`
	Nav  bool   `json:"nav"`
}

// siteNavs writes each docs tree's sidebar, (main)/_private/toc-<name>.md: a way back (to the tree holding it, or the
// main docs), its landing page, then its nav. Its pages show it instead of the main nav.
func siteNavs(trees []*docsTree, out map[string]string) {
	mounts := map[string]docsMount{}
	for _, t := range trees {
		mounts[t.Name] = docsMount{Path: t.mount, Nav: t.nav != ""}
		if t.nav == "" {
			continue
		}
		back := backLink
		if t.parent != nil {
			back = "- [← " + t.parent.Title + "](" + t.parent.mount + ")\n"
		}
		out[path.Dir(tocFile)+"/toc-"+t.Name+".md"] = "<!-- Generated by site/sync from " + t.src(siteToc) + ". Edit that file, then run site/sync. -->\n\n" +
			"# " + t.Title + "\n\n" + back + "- [Home](" + t.mount + ")\n" + t.nav
	}
	j, _ := json.MarshalIndent(mounts, "", "  ") // sorted by name
	out[siteNavsOut] = siteNavsHead + string(j) + "\n"
}

// readMounts reads site-navs.js's docs paths (from want, or the copy on disk), or nil.
func readMounts(content string) map[string]docsMount {
	var mounts map[string]docsMount
	if i := strings.Index(content, "module.exports = "); i >= 0 {
		_ = json.Unmarshal([]byte(content[i+len("module.exports = "):]), &mounts)
	}
	return mounts
}

// isPage reports whether a site file is a Markdown page (sync marks the ones it writes).
func isPage(f string) bool { return strings.HasSuffix(f, ".md") }

// handInMounts lists hand-written pages inside the folders docs trees are copied to: the folder belongs to the tree,
// so a page there would be lost (or mistaken for a stale copy).
func handInMounts(root string, trees []*docsTree, out map[string]string) []string {
	var bad []string
	for _, t := range trees {
		if checkMount(t.mount) != "" {
			continue
		}
		_ = filepath.WalkDir(filepath.Join(root, mountDir(t.mount)), func(full string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(root, full)
			rel = filepath.ToSlash(rel)
			if _, ok := out[rel]; ok || !isPage(rel) {
				return nil
			}
			if raw, err := os.ReadFile(full); err == nil && !strings.Contains(string(raw), generatedPrefix) {
				bad = append(bad, rel+": a hand-written page in "+t.mount+", where "+t.Dir+"/"+docsDir+" goes (`path:`); move it into that folder")
			}
			return nil
		})
	}
	sort.Strings(bad)
	return bad
}

// navLink is a page a nav lists, and the folder whose docs it comes from.
type navLink struct {
	Section, Title, URL, From string
}

// readmeURL is the extension's README page, its technical reference: /docs/extensions/<name>.
func readmeURL(p *extension) string { return "/docs/extensions/" + p.Name }

// extPageRe matches an extension's page URL (/docs/extensions/<name>), not its guides below it.
var extPageRe = regexp.MustCompile(`^/docs/extensions/[^/#?]+$`)

// mainNav is the main nav (_private/toc.md, otherwise hand-written) with each top-level docs tree linked in the section
// its index.md names, and any other page that sets `section:`. A tree inside another's path is linked in that tree's
// nav instead, so a line linking it here is dropped, as is a link to an extension that no longer exists.
func mainNav(root string, m *manifest) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, tocFile))
	if err != nil {
		return "", err
	}
	docs := map[string][]navLink{} // section -> the docs pages it links
	owned := map[string]bool{}     // the URLs sync links (or drops)
	for _, t := range m.trees {
		owned[t.mount] = true
		if t.parent == nil {
			docs[t.section] = append(docs[t.section], navLink{Section: t.section, Title: t.Title, URL: t.mount, From: t.Dir})
		}
		for _, l := range t.links {
			docs[l.Section] = append(docs[l.Section], l)
			owned[l.URL] = true
		}
	}
	exists := map[string]bool{"/docs/extensions/all": true, "/docs/extensions/apis": true} // every extension's page, and the two pages beside them
	for _, p := range m.Extensions {
		exists["/docs/extensions/"+p.Name] = true
	}
	// gone is a link to the page of an extension that no longer exists (a removed or renamed one): dropped too
	gone := func(url string) bool { return extPageRe.MatchString(url) && !exists[url] }
	nav, err := mergeNav(string(raw), tocFile, docs, owned, gone)
	if err != nil {
		return "", err
	}
	return nav, intoOtherNavs(nav, m.trees)
}

// navLanding is the landing page of each nav that isn't a docs tree's: the paths under it are in that nav's group of
// the docs sidebar.
var navLanding = []struct{ prefix, landing string }{
	{"/docs/extensions", "/docs/extensions"},
	{"/docs/writing-an-extension", "/docs/extensions"},
	{"/docs/how-pocketone-fits-together", "/docs/extensions"},
	{"/docs/contracts", "/docs/contracts"},
	{"/docs/reference/javascript", "/docs/reference/javascript"},
	{"/docs/reference/go", "/docs/reference/go"},
	{"/docs/rest", "/docs/rest"},
}

// intoOtherNavs fails when the main nav links a page that another nav's group in the docs sidebar already lists,
// other than that nav's landing page (the group's own link): the page would be in the sidebar twice. Link the landing
// page, or list the page only in its own nav.
func intoOtherNavs(nav string, trees []*docsTree) error {
	landing := func(url string) string {
		best := ""
		for _, t := range trees {
			if t.nav != "" && (url == t.mount || strings.HasPrefix(url, t.mount+"/")) && len(t.mount) > len(best) {
				best = t.mount
			}
		}
		if best != "" {
			return best
		}
		for _, l := range navLanding {
			if url == l.prefix || strings.HasPrefix(url, l.prefix+"/") {
				return l.landing
			}
		}
		return ""
	}
	var problems []string
	for _, line := range strings.Split(nav, "\n") {
		m := tocLinkRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		url := strings.TrimSuffix(strings.SplitN(m[2], "#", 2)[0], "/")
		if l := landing(url); l != "" && l != url {
			problems = append(problems, fmt.Sprintf("%s: %s is in the %s group already; link %s, or list it only in that nav", tocFile, url, l, l))
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// mergeNav links docs (section -> links) in a nav (`# Heading` lines and `- [Title](url)` links): each section's links
// at the end of its list, by their text. Sync owns every URL in owned: a line that links one in the section its link
// names keeps its place (with sync's text), so the nav can order them among its own links; anywhere else it's
// dropped, so moving a page to another section is a front matter change. drop, if set, drops other links too. A
// section that isn't in the nav fails.
func mergeNav(raw, where string, docs map[string][]navLink, owned map[string]bool, drop func(string) bool) (string, error) {
	placed := map[string]bool{} // owned links the nav already has in their section: they stay where they are
	skip := func(url string) bool { return owned[url] || drop != nil && drop(url) }
	var out []string
	section := ""
	flush := func() { // the section's docs links, after its own
		for _, l := range docs[section] {
			if !placed[l.URL] {
				out = append(out, "- ["+l.Title+"]("+l.URL+")")
			}
		}
		delete(docs, section)
	}
	// flushEmpty links the current section's docs when it had no links of its own to follow: under its heading
	flushEmpty := func() {
		left := 0
		for _, l := range docs[section] {
			if !placed[l.URL] {
				left++
			}
		}
		if left == 0 {
			delete(docs, section)
			return
		}
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		out = append(out, "")
		flush()
		out = append(out, "")
	}
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	for i, l := range lines {
		if m := tocLinkRe.FindStringSubmatch(l); m != nil && skip(m[2]) {
			for _, d := range docs[section] {
				if d.URL == m[2] && !placed[d.URL] {
					placed[d.URL] = true
					out = append(out, "- ["+d.Title+"]("+d.URL+")")
				}
			}
			continue
		}
		if h := h1Re.FindStringSubmatch(l); h != nil {
			flushEmpty() // a section with no links of its own still gets its docs
			section = h[1]
		}
		out = append(out, l)
		// a section's list ends at its last link: the next line is blank (or the file ends) and what follows isn't a link
		if tocLinkRe.MatchString(l) && section != "" {
			rest := ""
			for _, n := range lines[i+1:] {
				if m := tocLinkRe.FindStringSubmatch(n); m != nil && skip(m[2]) {
					continue
				}
				if strings.TrimSpace(n) != "" {
					rest = n
					break
				}
			}
			if !tocLinkRe.MatchString(rest) {
				flush()
			}
		}
	}
	flushEmpty()
	if len(docs) > 0 {
		var bad []string
		for s, ls := range docs {
			for _, l := range ls {
				bad = append(bad, fmt.Sprintf("%s/%s (%s): section %q isn't a heading of %s", l.From, docsDir, l.URL, s, where))
			}
		}
		sort.Strings(bad)
		return "", errors.New(strings.Join(bad, "\n"))
	}
	return strings.Join(out, "\n") + "\n", nil
}

// featuresDir is the site's Features hub (/docs/features): its index.md links each feature's walkthrough, which is
// its extension's docs (ext/<name>/docs).
const featuresDir = "site/pb_pages/(main)/docs/features"

// handCarried lists the pages the site holds that belong to an extension: a walkthrough of one feature is that
// extension's docs, ext/<name>/docs, so the site never carries a copy that drifts from it.
func handCarried(root string) []string {
	var out []string
	entries, _ := os.ReadDir(filepath.Join(root, featuresDir))
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || n != "index.md" && (strings.HasSuffix(n, ".md") || strings.HasSuffix(n, ".ejs")) {
			out = append(out, featuresDir+"/"+n+": a feature's walkthrough is its extension's docs; move it to ext/<name>/docs (index.md, with `path:` and `section:`) and link it from "+featuresDir+"/index.md")
		}
	}
	return out
}
