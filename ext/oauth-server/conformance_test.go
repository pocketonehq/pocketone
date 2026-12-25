package oauthserver_test

import (
	"testing"

	"pocketone.dev/ext/api-tokens"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/oauth-server"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return oauthserver.New(oauthserver.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New(), apitokens.New(apitokens.Config{})}})
}
