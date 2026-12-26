package superdash_test

import (
	"testing"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash/superdashtest"
)

// The footer has the version PocketBase's own dashboard shows, whatever the product's is. Not parallel: it sets both.
func TestVersion(t *testing.T) {
	was, product := extkit.PocketOneVersion, extkit.Version
	defer func() { extkit.PocketOneVersion, extkit.Version = was, product }()
	extkit.Version = "5.0.0"

	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const docs = `href="https://pocketone.dev/docs"`
	for version, shown := range map[string]string{"dev": "dev", "dev+87f81fd2": "dev+87f81fd2", "0.0.2": "v0.0.2"} {
		extkit.PocketOneVersion = version
		s.Page("/_/", super, 200, []string{docs, ">PocketOne " + shown + "</a>"}, []string{">PocketBase ", "5.0.0"})
	}
	s.Page("/_/", user, 200, nil, []string{docs, ">PocketOne "})
}
