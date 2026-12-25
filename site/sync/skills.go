package main

// The hand-written files of the Agent Skills (agent/skills/<skill>/*.md). Two lists in them are generated, between
// markers: the extension table (skill:extensions) and the contract ids (skill:contracts). checkSkills refuses a skill
// that breaks the Agent Skills spec (https://agentskills.io/specification) or links to a file it doesn't have.

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	skillsDir = "agent/skills"
	// maxSkillDescription and maxSkillName are the spec's limits, in characters.
	maxSkillDescription = 1024
	maxSkillName        = 64
)

// skillFields are the front matter fields the spec has. Some tools refuse a skill with any other.
var skillFields = []string{"name", "description", "license", "compatibility", "metadata", "allowed-tools"}

var (
	skillNameRe  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	skillFieldRe = regexp.MustCompile(`^([A-Za-z_-]+):\s*(.*)$`)
	skillLinkRe  = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	skillFenceRe = regexp.MustCompile("(?ms)^```.*?^```")
)

// skillFiles adds every skill's hand-written files to out, with their generated lists filled in, and checks them.
// Call it when out has the skills' reference files.
func skillFiles(root string, m *manifest, out map[string]string) error {
	lists := map[string]string{
		"extensions": skillExtensions(root, m),
		"contracts":  skillContracts(root, m),
	}
	srcs, err := filepath.Glob(filepath.Join(root, skillsDir, "*", "*.md"))
	if err != nil {
		return err
	}
	var problems []string
	for _, full := range srcs {
		rel, _ := filepath.Rel(root, full)
		rel = filepath.ToSlash(rel)
		raw, err := os.ReadFile(full)
		if err != nil {
			return err
		}
		text := string(raw)
		for name, list := range lists {
			if text, err = fillList(text, name, list); err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
		}
		out[rel] = text
	}
	for _, full := range srcs {
		rel, _ := filepath.Rel(root, full)
		rel = filepath.ToSlash(rel)
		for _, p := range skillProblems(rel, out[rel], func(file string) bool { return skillHas(root, file, out) }) {
			problems = append(problems, rel+": "+p)
		}
	}
	if len(problems) > 0 {
		return errors.New("Agent Skills:\n  " + strings.Join(problems, "\n  "))
	}
	return nil
}

// fillList replaces what's between a list's markers. A file without them is left as it is.
func fillList(text, name, list string) (string, error) {
	start, end := "<!-- skill:"+name+" ", "<!-- /skill:"+name+" -->"
	i, j := strings.Index(text, start), strings.Index(text, end)
	if i < 0 && j < 0 {
		return text, nil
	}
	if i < 0 || j < i {
		return "", fmt.Errorf("the %q list needs both of its markers, in order", name)
	}
	head := i + strings.IndexByte(text[i:], '\n') + 1 // the start marker's line stays
	return text[:head] + "\n" + list + "\n" + text[j:], nil
}

// skillExtensions is the extension table, in the catalogue's groups.
func skillExtensions(root string, m *manifest) string {
	var b strings.Builder
	b.WriteString("| Extension | In `pocketone` | What it's for |\n|---|---|---|\n")
	for _, g := range m.Groups {
		fmt.Fprintf(&b, "| **%s** |  |  |\n", g.Title)
		for _, p := range m.Extensions {
			if p.Group == g.ID {
				fmt.Fprintf(&b, "| %s (`%s`) | %s | %s |\n", p.Title, p.Name, availability(root, m, p), p.Summary)
			}
		}
	}
	return b.String()
}

// availability is whether an app run by the stock binary has the extension.
func availability(root string, m *manifest, p *extension) string {
	_, version := ownersAndVersion(readFile(root, "ext/"+p.Name+"/README.md"))
	switch {
	case p.Link != "":
		return "Go library"
	case version == "0.0.0":
		return "planned"
	case m.ref == nil || !m.ref.modules["pocketone.dev/ext/"+p.Name]:
		return "Go build"
	case p.Group == "many" || p.Group == "services":
		return "host"
	}
	return "yes"
}

// skillContracts lists the contract ids by kind. Their pages are at one path, which the skill gives once.
func skillContracts(root string, m *manifest) string {
	var wire, internal []string
	for _, c := range m.contracts {
		id := "`" + c.ID + "`"
		if isWire(filepath.Join(root, path.Dir(c.Src))) {
			wire = append(wire, id)
		} else {
			internal = append(internal, id)
		}
	}
	slices.Sort(wire)
	slices.Sort(internal)
	return "- **Wire** (HTTP, `pocketone remote`, MCP): " + strings.Join(wire, ", ") + "\n" +
		"- **Internal** (only code in the app): " + strings.Join(internal, ", ") + "\n"
}

// wireRe is what makes a contract a wire contract, as in .github/extensions/contracts.go: an operation, or an API its
// provider writes by hand. The binary can't say, since it doesn't have every contract (billing/v1).
var wireRe = regexp.MustCompile(`(?m)^\s*//op: |extkit\.Routed\(`)

// isWire says whether clients can call the contract whose package is in dir.
func isWire(dir string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	return slices.ContainsFunc(files, func(f string) bool {
		src, err := os.ReadFile(f)
		return err == nil && !strings.HasSuffix(f, "_test.go") && wireRe.Match(src)
	})
}

// skillHas reports whether a file will be there after this run: made by it, or another tool's and on disk.
func skillHas(root, file string, out map[string]string) bool {
	if _, ok := out[file]; ok {
		return true
	}
	if strings.Contains(file, "/reference/") && !ownedElsewhere(file) {
		// a folder of this run's files, or a page it no longer makes
		for p := range out {
			if under(p, strings.TrimSuffix(file, "/")) {
				return true
			}
		}
		return false
	}
	_, err := os.Stat(filepath.Join(root, file))
	return err == nil
}

// skillProblems is what's wrong with one hand-written file of a skill.
func skillProblems(rel, text string, has func(file string) bool) []string {
	var problems []string
	bad := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if path.Base(rel) == "SKILL.md" {
		fm := skillFront(text)
		name, desc := fm["name"], fm["description"]
		if folder := path.Base(path.Dir(rel)); name != folder {
			bad("name %q isn't its folder's, %q", name, folder)
		}
		if !skillNameRe.MatchString(name) || len(name) > maxSkillName {
			bad("name %q: lowercase letters, digits and single hyphens, at most %d", name, maxSkillName)
		}
		if n := len([]rune(desc)); n == 0 || n > maxSkillDescription {
			bad("the description has %d characters; it needs 1 to %d", n, maxSkillDescription)
		}
		for k := range fm {
			if !slices.Contains(skillFields, k) {
				bad("front matter field %q isn't in the Agent Skills spec", k)
			}
		}
	}
	for _, l := range skillLinkRe.FindAllStringSubmatch(skillFenceRe.ReplaceAllString(text, ""), -1) {
		target, _, _ := strings.Cut(l[1], "#")
		if target == "" || strings.Contains(target, ":") {
			continue // a heading in this file, or a URL
		}
		if !has(path.Join(path.Dir(rel), target)) {
			bad("links to %s, which doesn't exist", l[1])
		}
	}
	slices.Sort(problems)
	return problems
}

// skillFront is a skill's top-level front matter fields. A folded value's lines (`description: >-`) are joined.
func skillFront(text string) map[string]string {
	fm := map[string]string{}
	key := ""
	for _, line := range strings.Split(strings.Trim(frontStripRe.FindString(text), "\n"), "\n") {
		if f := skillFieldRe.FindStringSubmatch(line); f != nil {
			key = f[1]
			fm[key] = strings.Trim(strings.TrimPrefix(f[2], ">-"), `"`)
		} else if key != "" && strings.HasPrefix(line, " ") {
			fm[key] = strings.TrimSpace(fm[key] + " " + strings.TrimSpace(line))
		}
	}
	return fm
}
