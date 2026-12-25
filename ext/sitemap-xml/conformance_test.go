package sitemapxml_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	sitemapxml "pocketone.dev/ext/sitemap-xml"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return sitemapxml.New(sitemapxml.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}
