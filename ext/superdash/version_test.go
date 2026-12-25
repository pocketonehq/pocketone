package superdash_test

import (
	"os"
	"regexp"
	"testing"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash/superdashtest"
)

// The version shown is the one PocketBase's own dashboard shows. Not parallel: it sets the build's version.
func TestVersions(t *testing.T) {
	env, err := os.ReadFile("../../ui/.env")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^PB_VERSION\s*=\s*"v?([^"]+)"`).FindSubmatch(env)
	if m == nil {
		t.Fatal("no PB_VERSION in ui/.env")
	}
	was := extkit.Version
	defer func() { extkit.Version = was }()

	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	docs, pocketBase := `href="https://pocketone.dev/docs"`, ">PocketBase "+string(m[1])+"</a>"
	extkit.Version = "dev"
	s.Page("/_/", super, 200, []string{docs, pocketBase}, []string{">PocketOne "})
	extkit.Version = "9.8.7-test"
	s.Page("/_/", super, 200, []string{docs, pocketBase, ">PocketOne 9.8.7-test</a>"}, nil)
	s.Page("/_/", user, 200, nil, []string{docs, ">PocketBase ", ">PocketOne "})
}
