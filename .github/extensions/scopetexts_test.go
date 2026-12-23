package main

import (
	"os"
	"strings"
	"testing"
)

func TestCheckScopeTexts(t *testing.T) {
	t.Chdir(t.TempDir())
	put := func(dir, entries string) contract {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, dir+"/zz_contract.go", "var W = extkit.NewWire(x,\n\tops,\n).Allows(map[string]string{\n"+entries+"})\n")
		return contract{Dir: dir}
	}
	a := put("a", "\t\"llm\":      \"Call \\\"models\\\"\",\n\t\"llm:read\": \"List them\",\n")
	same := put("b", "\t\"llm\": \"Call \\\"models\\\"\",\n")
	if got := checkScopeTexts([]contract{a, same}); len(got) != 0 {
		t.Fatalf("same texts: %v", got)
	}
	named := func(dir, title string) contract {
		c := put(dir, "")
		write(t, dir+"/zz_contract.go", "var W = extkit.NewWire(x,\n).Titles(map[string]string{\n\t\"llm\": \""+title+"\",\n}).Allows(map[string]string{\n\t\"llm\": \"Call them\",\n})\n")
		return c
	}
	if got := checkScopeTexts([]contract{named("d", "AI models"), named("e", "Models")}); len(got) != 1 || !strings.Contains(got[0], "//contract:title") {
		t.Fatalf("different names: %v", got)
	}
	other := put("c", "\t\"llm:read\": \"List the models\",\n")
	got := checkScopeTexts([]contract{a, same, other})
	if len(got) != 1 || !strings.HasPrefix(got[0], "c: ") || !strings.Contains(got[0], `"llm:read"`) {
		t.Fatalf("different texts: %v", got)
	}
}
