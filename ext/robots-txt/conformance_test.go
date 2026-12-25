package robotstxt_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	robotstxt "pocketone.dev/ext/robots-txt"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return robotstxt.New() })
}
