package billing_test

import (
	"testing"

	"pocketone.dev/ext/billing"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return billing.New(billing.Config{}) })
}
