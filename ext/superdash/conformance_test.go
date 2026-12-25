package superdash_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/superdash"
)

func TestConformance(t *testing.T) {
	const why = "it is the dashboard: it takes over PocketBase's own dashboard address"
	routes := map[string]string{
		superdash.HomePath + "{$}": why, superdash.LoginPath: why, superdash.LogoutPath: why, superdash.ClassicPath + "{path...}": why,
	}
	for _, plugin := range []string{"collections", "schema", "api-preview", "sql", "mail", "application", "superusers", "logs", "crons", "backups", "storage"} {
		routes[superdash.HomePath+plugin+"/{path...}"] = why
	}
	conformance.Run(t, func() extkit.Extension { return superdash.New(superdash.Config{}) }, conformance.Options{AllowRoutes: routes})
}
