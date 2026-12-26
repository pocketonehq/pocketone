package sitemapxml

import (
	"embed"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	superdashv1 "pocketone.dev/ext/contracts/superdash/pages/v1"
)

//go:embed all:superdash
var superdashFiles embed.FS

// provideSuperdash adds this extension's pages, the Pages files in superdash/, to Superdash.
func provideSuperdash(app core.App) {
	superdashv1.Contract.Provide(app, superdashv1.Folder("sitemap-xml", superdashFiles, "superdash"))
}
