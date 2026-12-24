package llmstxt_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	llmstxt "pocketone.dev/ext/llms-txt"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return llmstxt.New() },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}
