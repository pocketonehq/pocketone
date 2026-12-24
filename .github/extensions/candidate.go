package main

// Release candidates (.github/candidate.sh). A candidate is main plus one commit that stamps the changelogs.
//
// `prepare-release` picks the version and stamps it. `merge-release vX.Y.Z`, once a candidate is released, brings its
// stamped changelogs and versions back to a main that has moved on: the released lines move under the version's
// heading, and lines main gained since stay under `## Unreleased`.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var errNothingToRelease = errors.New("nothing to release")

// nextVersionFile names the next release when it isn't simply the next number, e.g. v0.1.0. Once that version is
// released the file no longer counts.
const nextVersionFile = ".github/next-version"

var (
	anyVersionRe     = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	releaseVersionRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z-]+)\.(\d+))?$`)
)

// nextRelease is the version after v: the next number of a prerelease (v0.0.1-alpha.16 → v0.0.1-alpha.17), else the
// next patch.
func nextRelease(v string) (string, error) {
	m := releaseVersionRe.FindStringSubmatch(v)
	if m == nil {
		return "", fmt.Errorf("can't tell what follows %q: put the next version in %s", v, nextVersionFile)
	}
	if m[4] != "" {
		n, _ := strconv.Atoi(m[5])
		return fmt.Sprintf("v%s.%s.%s-%s.%d", m[1], m[2], m[3], m[4], n+1), nil
	}
	n, _ := strconv.Atoi(m[3])
	return fmt.Sprintf("v%s.%s.%d", m[1], m[2], n+1), nil
}

// newestVersion is the version of a changelog's first stamped section.
func newestVersion(src string) string {
	for _, l := range strings.Split(src, "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == "##" && anyVersionRe.MatchString(f[1]) {
			return f[1]
		}
	}
	return ""
}

// candidateVersion is the version main's next release gets: wanted (what nextVersionFile says) until that is released,
// else the number after the last release.
func candidateVersion(rootLog, wanted string, tagged func(string) bool) (string, error) {
	last := newestVersion(rootLog)
	if last == "" {
		return "", fmt.Errorf("%s has no released version", rootChangelog)
	}
	if !tagged(last) {
		return "", fmt.Errorf("%s has a section for %s, which isn't released: put its lines under `## Unreleased` (and the version in %s)", rootChangelog, last, nextVersionFile)
	}
	if wanted != "" && !tagged(wanted) {
		if !anyVersionRe.MatchString(wanted) {
			return "", fmt.Errorf("%s: %q isn't a version like v0.1.0", nextVersionFile, wanted)
		}
		return wanted, nil
	}
	if wanted != "" && wanted != last && !strings.Contains(rootLog, "\n## "+wanted+" ") {
		return "", fmt.Errorf("%s is tagged, but %s on main doesn't have it yet: after-release.yml merges it back", wanted, rootChangelog)
	}
	version, err := nextRelease(last)
	if err == nil && tagged(version) {
		err = fmt.Errorf("%s is tagged, but %s on main doesn't have it yet: after-release.yml merges it back", version, rootChangelog)
	}
	return version, err
}

// prepareRelease stamps the next release and returns its version.
func prepareRelease(date string, tagged func(string) bool) (string, error) {
	raw, err := os.ReadFile(rootChangelog)
	if err != nil {
		return "", err
	}
	wanted, err := os.ReadFile(nextVersionFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	version, err := candidateVersion(string(raw), strings.TrimSpace(string(wanted)), tagged)
	if err != nil {
		return "", err
	}
	_, err = release(version, date)
	return version, err
}

// changelogItem is a bullet with its continuation lines, or a paragraph, under a `### ` heading ("" before the first).
type changelogItem struct{ heading, text string }

// spaced says which items have a blank line before them.
func changelogItems(body string) (items []changelogItem, spaced []bool) {
	heading, open, blank := "", false, false
	for _, l := range strings.Split(body, "\n") {
		switch {
		case strings.HasPrefix(l, "### "):
			heading, open = strings.TrimRight(l, " \t"), false
		case strings.TrimSpace(l) == "":
			// a blank line ends an item unless an indented line follows (handled below)
			if open {
				items[len(items)-1].text += "\n"
			}
		case open && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")):
			items[len(items)-1].text += "\n" + l
		case open && !strings.HasPrefix(l, "- ") && !strings.HasSuffix(items[len(items)-1].text, "\n"):
			items[len(items)-1].text += "\n" + l // a wrapped line
		default:
			items, spaced, open = append(items, changelogItem{heading, l}), append(spaced, blank), true
		}
		blank = strings.TrimSpace(l) == ""
	}
	for i := range items {
		items[i].text = strings.TrimRight(items[i].text, "\n")
	}
	return items, spaced
}

// mergeChangelog returns main's changelog with the release's stamped section in it. base is the changelog the release
// was stamped from, released the stamped one, ours main's now. An unreleased line that was changed or removed on main
// after the release was stamped is an error: whether the release or main is right is for a person to say.
func mergeChangelog(base, released, ours string) (string, error) {
	_, baseBody, _, ok1 := unreleased(base)
	_, _, releasedRest, ok2 := unreleased(released)
	before, body, after, ok3 := unreleased(ours)
	if !ok1 || !ok2 || !ok3 {
		return "", errors.New("no `## Unreleased` section")
	}
	shipped := map[changelogItem]int{}
	was, _ := changelogItems(baseBody)
	for _, it := range was {
		shipped[it]++
	}
	var left strings.Builder
	heading := ""
	items, spaced := changelogItems(body)
	for i, it := range items {
		if shipped[it] > 0 {
			shipped[it]--
			continue
		}
		if it.heading != heading {
			left.WriteString("\n" + it.heading + "\n")
			heading = it.heading
			left.WriteString("\n")
		} else if left.Len() == 0 || spaced[i] {
			left.WriteString("\n")
		}
		left.WriteString(it.text + "\n")
	}
	for it, n := range shipped {
		if n > 0 {
			return "", fmt.Errorf("this line was released, but main changed or removed it since: %s", it.text)
		}
	}
	section := releasedRest // the first `## ` section: the release's
	if section == "" {
		return "", errors.New("the release has no stamped section")
	}
	if i := strings.Index(section[1:], "\n## "); i >= 0 {
		section = section[:i+2]
	}
	return before + "## Unreleased\n" + left.String() + "\n" + strings.Trim(section, "\n") + "\n\n" + strings.TrimLeft(after, "\n"), nil
}

// mergeRelease applies the release tagged version to the checked-out main: every changelog it stamped and every
// extension version it raised. The rest of a candidate's commit is generated files, which main builds itself.
func mergeRelease(version string) ([]string, error) {
	out, err := git("merge-base", version, "HEAD")
	if err != nil {
		return nil, err
	}
	base := strings.TrimSpace(out)
	names, err := git("diff", "--name-only", base, version)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, f := range strings.Fields(names) {
		isLog := f == rootChangelog || regexp.MustCompile(`^ext/[^/]+/CHANGELOG\.md$`).MatchString(f)
		if !isLog && !regexp.MustCompile(`^ext/[^/]+/README\.md$`).MatchString(f) {
			continue
		}
		was, err1 := git("show", base+":"+f)
		now, err2 := git("show", version+":"+f)
		if err := errors.Join(err1, err2); err != nil {
			return nil, err
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("%s was released, but main doesn't have it: %w", f, err)
		}
		if isLog {
			merged, err := mergeChangelog(was, now, string(raw))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f, err)
			}
			files[f] = merged
			continue
		}
		from, to, ours := readFront(was)["version"], readFront(now)["version"], readFront(string(raw))["version"]
		if from == to {
			continue
		}
		if ours != from {
			return nil, fmt.Errorf("%s: the release raised version %s to %s, but main has %s", f, from, to, ours)
		}
		files[f] = setVersion(string(raw), to)
	}
	if _, ok := files[rootChangelog]; !ok {
		return nil, fmt.Errorf("%s didn't stamp %s", version, rootChangelog)
	}
	var changed []string
	for f, content := range files {
		if err := os.WriteFile(f, []byte(content), 0o644); err != nil {
			return nil, err
		}
		changed = append(changed, f)
	}
	return changed, nil
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

func gitTagged(version string) bool {
	return exec.Command("git", "rev-parse", "-q", "--verify", "refs/tags/"+version).Run() == nil
}
