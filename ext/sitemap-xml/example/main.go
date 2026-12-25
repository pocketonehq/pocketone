// Command example is a PocketBase app with a generated /sitemap.xml: pb_public's HTML files plus URLs the app adds
// itself. Run `go run . serve` and open http://127.0.0.1:8090/sitemap.xml.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	sitemapxml "pocketone.dev/ext/sitemap-xml"
)

func main() {
	app := pocketbase.New()
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), sitemapxml.New(sitemapxml.Config{})}, nil, nil); err != nil {
		log.Fatal(err)
	}
	sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "example", Entries: func(*core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
		return []sitemapxmlv1.Entry{{Path: "/"}, {Path: "/pricing"}}, nil
	}})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
