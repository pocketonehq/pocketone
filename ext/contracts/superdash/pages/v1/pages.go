// Package superdashv1 is the superdash.pages/v1 contract: the pages an extension adds to Superdash, the
// dashboard at /_/. They are a folder of Pages files, with a +superdash.ts that says where they are in the sidebar.
// Superdash joins every extension's folder with its own files and the app's (pb_pages/_superdash) into one site.
//
// Provided by any extension with something to show; consumed by Superdash.
package superdashv1

import (
	"io/fs"

	"pocketone.dev/ext/extkit"
)

// Pages is an extension's folder in the dashboard.
type Pages struct {
	// Name is the folder's name, and so its pages' address: the pages of "bulkmail" are under /_/bulkmail/. Lowercase
	// letters, digits and dashes.
	Name string

	// Files are what's in the folder.
	Files fs.FS
}

// Folder is the pages called name whose files are in dir of files, which is usually an embed.FS. Embed with
// "all:", or a _private folder is left out.
func Folder(name string, files fs.FS, dir string) Pages {
	sub, err := fs.Sub(files, dir)
	if err != nil {
		panic("superdash.pages/v1: " + err.Error()) // dir isn't a valid path
	}
	return Pages{Name: name, Files: sub}
}

// Contract is superdash.pages/v1.
var Contract = extkit.NewContract[Pages]("superdash.pages/v1", extkit.Many)
