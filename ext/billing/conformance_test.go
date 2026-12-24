package billing_test

import (
	"testing"

	"pocketone.dev/ext/billing"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return billing.New(billing.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}
