package searchv1

import (
	"embed"
	"io/fs"
)

//go:embed ui
var uiFiles embed.FS

// The dashboard's Settings → Extensions → Search page works for every provider: it calls only llm.search/v1.
var _ = func() bool {
	sub, _ := fs.Sub(uiFiles, "ui")
	Contract.UI("search", sub)
	return true
}()
