package robotstxt_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	robotstxt "pocketone.dev/ext/robots-txt"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return robotstxt.New() },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}
