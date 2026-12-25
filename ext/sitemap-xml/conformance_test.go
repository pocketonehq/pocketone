package sitemapxml_test

import (
	"testing"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	sitemapxml "pocketone.dev/ext/sitemap-xml"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return sitemapxml.New(sitemapxml.Config{}) })
}
