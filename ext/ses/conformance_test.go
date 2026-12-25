package ses_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/ses"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return ses.New(ses.Config{}) })
}
