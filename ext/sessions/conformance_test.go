package sessions_test

import (
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/mcp"
	"pocketone.dev/ext/sessions"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return sessions.New(sessions.Config{}) }, conformance.Options{
		Deps:  []extkit.Extension{kv.New()},
		Setup: func(app core.App) error { _, err := mcp.Register(app, mcp.Config{}); return err },
	})
}
