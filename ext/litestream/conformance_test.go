package litestream_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/litestream"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return litestream.New(litestream.Config{}) })
}
