// Package pluginv1 is the dashboard.plugin/v1 contract: what an extension adds to the app's dashboard. A plugin is a
// folder of Pages files: its pages, and a +plugin.ts that says where they are in the sidebar. The dashboard joins every
// plugin's folder with its own files and the app's (pb_pages/_superdash) into one site.
//
// Provided by any extension with something to show; consumed by the dashboard (Superdash).
package pluginv1

import (
	"io/fs"

	"pocketone.dev/ext/extkit"
)

// Plugin is a folder of the dashboard.
type Plugin struct {
	// Name is the folder's name, and so its pages' address: the pages of "bulkmail" are under /_/bulkmail/. Lowercase
	// letters, digits and dashes.
	Name string

	// Files are what's in the folder.
	Files fs.FS
}

// Folder is the plugin called name whose files are in dir of files, which is usually an embed.FS. Embed with
// "all:", or a _private folder is left out.
func Folder(name string, files fs.FS, dir string) Plugin {
	sub, err := fs.Sub(files, dir)
	if err != nil {
		panic("dashboard.plugin/v1: " + err.Error()) // dir isn't a valid path
	}
	return Plugin{Name: name, Files: sub}
}

// Contract is dashboard.plugin/v1.
var Contract = extkit.NewContract[Plugin]("dashboard.plugin/v1", extkit.Many)
