// Command example is a PocketBase app with search buckets: the llm extension embeds, search keeps the buckets. Run
// `go run . serve`, give the llm extension a provider with embedding models, then use it over HTTP as a superuser:
//
//	POST /api/_c/llm.search/v1/ensure   {"name": "docs"}
//	POST /api/_c/llm.search/v1/add      {"bucket": "docs", "name": "install.md", "text": "# Install\n..."}
//	POST /api/_c/llm.search/v1/search   {"buckets": ["docs"], "query": "how do I install it"}
//
// In page code the same is $llm.search.ensure(...), $llm.search.add(...) and await $llm.search.searchAsync(...). With
// Superdash in the build, AI → Search has pages for all of it.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/llm"
	llmsearch "pocketone.dev/ext/llm-search"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app)
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), llm.New(), llmsearch.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
