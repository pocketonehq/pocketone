package main

import (
	"path"
	"strings"
	"testing"
)

func TestFillList(t *testing.T) {
	in := "a\n<!-- skill:contracts (generated) -->\nold\n<!-- /skill:contracts -->\nb\n"
	want := "a\n<!-- skill:contracts (generated) -->\n\nnew\n\n<!-- /skill:contracts -->\nb\n"
	got, err := fillList(in, "contracts", "new\n")
	if err != nil || got != want {
		t.Fatalf("got %q, %v", got, err)
	}
	if again, _ := fillList(got, "contracts", "new\n"); again != want {
		t.Errorf("filling it again changed it: %q", again)
	}
	if got, err := fillList("no markers", "contracts", "new\n"); err != nil || got != "no markers" {
		t.Errorf("a file without the list: got %q, %v", got, err)
	}
	if _, err := fillList("<!-- skill:contracts x -->\n", "contracts", "new\n"); err == nil {
		t.Error("a list with no end marker passed")
	}
}

func TestSkillProblems(t *testing.T) {
	skill := func(front, body string) string { return "---\n" + front + "\n---\n\n" + body }
	good := "name: demo\ndescription: >-\n  Does a thing. Use when\n  someone asks."
	for _, c := range []struct{ name, text, want string }{
		{"good", skill(good, "[a](reference/a.md#part), [b](https://x.dev/b), [c](#here)\n```\n[d](nowhere.md)\n```\n"), ""},
		{"another name", skill("name: other\ndescription: Does a thing.", ""), "isn't its folder's"},
		{"no description", skill("name: demo", ""), "has 0 characters"},
		{"a long description", skill("name: demo\ndescription: "+strings.Repeat("x", 1025), ""), "has 1025 characters"},
		{"a field of one tool's", skill(good+"\npaths: x", ""), `"paths" isn't in the Agent Skills spec`},
		{"a broken link", skill(good, "[a](reference/gone.md)"), "links to reference/gone.md"},
	} {
		got := strings.Join(skillProblems("agent/skills/demo/SKILL.md", c.text, func(f string) bool {
			return f == "agent/skills/demo/reference/a.md"
		}), "; ")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSkillFrontJoinsFoldedLines(t *testing.T) {
	fm := skillFront("---\nname: demo\ndescription: >-\n  One: two\n  three.\n---\nbody: no\n")
	if fm["description"] != "One: two three." || len(fm) != 2 {
		t.Fatalf("got %q", fm)
	}
}

// The skill's two kinds are the contract catalogue's.
func TestSkillContractsMatchTheCatalogue(t *testing.T) {
	const root = "../.."
	contracts, _, err := loadContracts(root)
	if err != nil {
		t.Fatal(err)
	}
	catalogue := readFile(root, "ext/contracts/README.md")
	for _, c := range contracts {
		kind := "internal"
		if isWire(root + "/" + path.Dir(c.Src)) {
			kind = "wire"
		}
		if !strings.Contains(catalogue, "[`"+c.ID+"`]("+strings.TrimPrefix(c.Src, "ext/contracts/")+") | "+kind+" |") {
			t.Errorf("%s: %s here, not in the catalogue", c.ID, kind)
		}
	}
}
