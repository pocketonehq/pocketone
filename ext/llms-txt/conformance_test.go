package llmstxt_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	llmstxt "pocketone.dev/ext/llms-txt"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return llmstxt.New() })
}
