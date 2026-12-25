package sitemapxml

import (
	"embed"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

//go:embed all:superdash
var superdashFiles embed.FS

// provideSuperdash adds this extension's pages, the Pages files in superdash/, to Superdash.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Folder("sitemap-xml", superdashFiles, "superdash"))
}
