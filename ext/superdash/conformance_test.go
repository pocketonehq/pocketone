package superdash_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/superdash"
)

func TestConformance(t *testing.T) {
	const why = "it is the dashboard: it takes over PocketBase's own dashboard address"
	routes := map[string]string{superdash.LogoutPath: why, superdash.ColorSchemePath: why, superdash.SwitchPath: why}
	for _, path := range []string{"", "/{path...}", "/otp", "/code", "/forgot", "/oauth2", "/oauth2/{collection}/{provider}",
		"/confirm-verification", "/confirm-password-reset", "/confirm-email-change", "/pbinstall", "/pbinstall/backup", "/pbinstall/parts"} {
		routes[superdash.LoginPath+path] = why
	}
	conformance.Run(t, func() extkit.Extension { return superdash.New(superdash.Config{}) }, conformance.Options{AllowRoutes: routes})
}
