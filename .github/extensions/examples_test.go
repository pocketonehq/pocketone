package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A README's ## Example is a generated copy of example/main.go: syncExamples puts the example back whichever side
// changed, and regenerate.sh runs it, so main's pre-commit hook and regenerate job catch the drift.
func TestSyncExamplesFixesDrift(t *testing.T) {
	const code = "package main\n\nfunc main() {}\n"
	readme := func(body string) string {
		return "# X\n\n## Use\n\nuse it\n\n## Example\n\nRuns it.\n\n```go\n" + body + "```\n\n## License\n\nMIT\n"
	}
	for name, c := range map[string]struct{ example, readme string }{
		"example changed": {code + "// new line\n", readme(code)},
		"README edited":   {code, readme(code + "// edited only here\n")},
		"no block yet":    {code, "# X\n\n## Example\n\nRuns it.\n\n## License\n\nMIT\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.MkdirAll("ext/x/example", 0o755); err != nil {
				t.Fatal(err)
			}
			write(t, "ext/x/example/main.go", c.example)
			write(t, "ext/x/README.md", c.readme)

			changed, err := syncExamples()
			if err != nil {
				t.Fatal(err)
			}
			if len(changed) != 1 || changed[0] != "ext/x/README.md" {
				t.Fatalf("changed %v, want [ext/x/README.md]", changed)
			}
			src, _ := os.ReadFile("ext/x/README.md")
			if _, got, ok := exampleBlock(string(src)); !ok || got != c.example {
				t.Fatalf("README Example is %q, want example/main.go %q", got, c.example)
			}
			if !strings.HasSuffix(string(src), "## License\n\nMIT\n") {
				t.Fatalf("sections after Example lost:\n%s", src)
			}
			if again, _ := syncExamples(); len(again) != 0 {
				t.Fatalf("second run changed %v", again)
			}
		})
	}
}

// The guard is regenerate.sh running `extensions examples`: the pre-commit hook on main and site.yml's regenerate job
// both run that script, so dropping the line brings the drift back.
func TestRegenerateSyncsExamples(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "regenerate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\ngo run ./.github/extensions examples\n") {
		t.Fatal(".github/regenerate.sh must run `go run ./.github/extensions examples`")
	}
}

func write(t *testing.T, name, s string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
