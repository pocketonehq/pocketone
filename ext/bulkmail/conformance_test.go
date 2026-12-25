package bulkmail_test

import (
	"testing"

	"pocketone.dev/ext/bulkmail"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return bulkmail.New(bulkmail.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}
