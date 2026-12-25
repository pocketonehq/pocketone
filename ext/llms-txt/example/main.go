// Command example is a PocketBase app with a generated /llms.txt: the app's name, then a section the app adds itself.
// Run `go run . serve` and open http://127.0.0.1:8090/llms.txt. Put an llms.txt in pb_public and it answers instead.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"

	llmstxtv1 "pocketone.dev/ext/contracts/llmstxt/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	llmstxt "pocketone.dev/ext/llms-txt"
)

func main() {
	app := pocketbase.New()
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), llmstxt.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	llmstxtv1.Add(app, llmstxtv1.Section{Heading: "Docs", Content: "- [API](https://pocketbase.io/docs/api-records/): the records API", Source: "example"})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
