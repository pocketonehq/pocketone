package settingsv1

import (
	"embed"
	"io/fs"
)

//go:embed ui
var uiFiles embed.FS

// The settings forms work for every provider: a section with Fields is rendered from them, on the page of its Group
// (window.pocketone.settings.mount; "mail" is under the form on Settings → Mail settings) or, with no group, on
// its own page under Extensions in the Settings sidebar.
var _ = func() bool {
	sub, _ := fs.Sub(uiFiles, "ui")
	Contract.UI("settings", sub)
	return true
}()
