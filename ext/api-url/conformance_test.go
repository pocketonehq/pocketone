package apiurl_test

import (
	"testing"

	apiurl "pocketone.dev/ext/api-url"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return apiurl.New() })
}
