package settingsv1

import (
	"embed"
	"io/fs"
)

//go:embed ui
var uiFiles embed.FS

// The settings forms work for every provider: a section with Fields is rendered from them, on its own page
// under Extensions in the Settings sidebar or, for a feature with screens of its own, where it calls
// window.pocketone.settings.mount.
var _ = func() bool {
	sub, _ := fs.Sub(uiFiles, "ui")
	Contract.UI("settings", sub)
	return true
}()
