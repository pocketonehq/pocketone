package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCandidateVersion(t *testing.T) {
	log := func(v string) string { return "# C\n\n## Unreleased\n\n- x\n\n## " + v + " (2026-01-01)\n\n- old\n" }
	for _, c := range []struct{ log, wanted, tags, want, fails string }{
		{log("v0.0.1-alpha.16"), "", "v0.0.1-alpha.16", "v0.0.1-alpha.17", ""},
		{log("v0.1.0"), "", "v0.1.0", "v0.1.1", ""},
		{log("v0.0.1-alpha.16"), "v0.1.0", "v0.0.1-alpha.16", "v0.1.0", ""},
		{log("v0.1.0"), "v0.1.0", "v0.0.1-alpha.16 v0.1.0", "v0.1.1", ""}, // released: the file no longer counts
		{log("v0.0.1-alpha.16"), "v0.1.0", "v0.0.1-alpha.16 v0.1.0", "", "merges it back"},
		{log("v0.0.1-alpha.16"), "", "v0.0.1-alpha.16 v0.0.1-alpha.17", "", "merges it back"},
		{log("v0.0.1-alpha.16"), "0.1", "v0.0.1-alpha.16", "", "isn't a version"},
		{log("v0.1.0"), "", "v0.0.1-alpha.16", "", "isn't released"}, // stamped by hand
		{log("v0.1.0-rc1"), "", "v0.1.0-rc1", "", "can't tell"},
		{"# C\n\n## Unreleased\n", "", "", "", "no released version"},
	} {
		got, err := candidateVersion(c.log, c.wanted, func(v string) bool { return slices.Contains(strings.Fields(c.tags), v) })
		if c.fails != "" {
			if err == nil || !strings.Contains(err.Error(), c.fails) {
				t.Errorf("tags %q, wanted %q: got %q, %v; want an error with %q", c.tags, c.wanted, got, err, c.fails)
			}
		} else if err != nil || got != c.want {
			t.Errorf("tags %q, wanted %q: got %q, %v; want %q", c.tags, c.wanted, got, err, c.want)
		}
	}
}

const (
	logBase = "# C\n\n## Unreleased\n\n### Added\n\n- one\n- two\n  more of two\n\n### Fixed\n\n- fix\n\n## v1 (d)\n\n- old\n"
	logDone = "# C\n\n## Unreleased\n\n## v2 (d)\n\n### Added\n\n- one\n- two\n  more of two\n\n### Fixed\n\n- fix\n\n## v1 (d)\n\n- old\n"
)

func TestMergeChangelog(t *testing.T) {
	// main didn't move: exactly the release's file
	if got, err := mergeChangelog(logBase, logDone, logBase); err != nil || got != logDone {
		t.Fatalf("%v\n%s", err, got)
	}
	// main gained lines, one between released ones, one under a new heading, one repeating a released line, and a fixed
	// old section
	ours := "# C\n\n## Unreleased\n\n### Added\n\n- one\n- NEW\n- two\n  more of two\n\n### Changed\n\n- NEW2\n\n### Fixed\n\n- fix\n- fix\n\n## v1 (d)\n\n- old, corrected\n"
	want := "# C\n\n## Unreleased\n\n### Added\n\n- NEW\n\n### Changed\n\n- NEW2\n\n### Fixed\n\n- fix\n\n## v2 (d)\n\n### Added\n\n- one\n- two\n  more of two\n\n### Fixed\n\n- fix\n\n## v1 (d)\n\n- old, corrected\n"
	if got, err := mergeChangelog(logBase, logDone, ours); err != nil || got != want {
		t.Fatalf("%v\n%s", err, got)
	}
	// paragraphs and code keep their blank lines
	para := "- step:\n\nFirst.\n\nSecond.\n\n```\na\n\nb\n```\n"
	got, err := mergeChangelog(logBase, logDone, strings.Replace(logBase, "### Fixed", para+"\n### Fixed", 1))
	if err != nil || !strings.Contains(got, "## Unreleased\n\n### Added\n\n"+para+"\n## v2") {
		t.Fatalf("%v\n%s", err, got)
	}
	// a released line edited on main since is for a person
	if _, err := mergeChangelog(logBase, logDone, strings.Replace(logBase, "- one", "- one, better", 1)); err == nil || !strings.Contains(err.Error(), "- one") {
		t.Fatalf("an edited line: %v", err)
	}
}

// The whole round: main is stamped on a side commit and tagged, main moves on, the release is merged back.
func TestPrepareAndMergeRelease(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "core.hooksPath=/dev/null"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(p, s string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }
	t.Chdir(dir)
	run("init", "-q", "-b", "main")
	write("CHANGELOG.md", "# P\n\n## Unreleased\n\n- core\n\n## v0.0.1-alpha.1 (2026-01-01)\n\n- old\n")
	write("ext/pages/README.md", "---\nversion: 0.0.1\ntitle: Pages\n---\n# Pages\n")
	write("ext/pages/CHANGELOG.md", "# Pages\n\n## Unreleased\n\n- shipped\n\n## 0.0.1 (2026-01-01)\n\n- old\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	run("tag", "v0.0.1-alpha.1")

	run("checkout", "-q", "--detach")
	v, err := prepareRelease("2026-02-02", gitTagged)
	if err != nil || v != "v0.0.1-alpha.2" {
		t.Fatalf("%q %v", v, err)
	}
	run("commit", "-qam", v)
	run("tag", v)

	run("checkout", "-q", "main")
	write("ext/pages/CHANGELOG.md", strings.Replace(read("ext/pages/CHANGELOG.md"), "- shipped\n", "- shipped\n- later\n", 1))
	run("commit", "-qam", "two")
	if _, err := prepareRelease("2026-02-03", gitTagged); err == nil || !strings.Contains(err.Error(), "merges it back") {
		t.Fatalf("preparing before the merge back: %v", err)
	}
	if _, err := mergeRelease(v); err != nil {
		t.Fatal(err)
	}
	if got, want := read("ext/pages/CHANGELOG.md"), "# Pages\n\n## Unreleased\n\n- later\n\n## 0.0.2 (2026-02-02)\n\n- shipped\n\n## 0.0.1 (2026-01-01)\n\n- old\n"; got != want {
		t.Errorf("pages:\n%s", got)
	}
	if !strings.Contains(read("ext/pages/README.md"), "version: 0.0.2\n") {
		t.Error("pages' version isn't raised")
	}
	if got := newestVersion(read("CHANGELOG.md")); got != v {
		t.Errorf("root changelog's newest is %q", got)
	}
	run("commit", "-qam", "back")
	if v, err := prepareRelease("2026-02-03", gitTagged); err != nil || v != "v0.0.1-alpha.3" {
		t.Errorf("the next one: %q %v", v, err)
	}
}
