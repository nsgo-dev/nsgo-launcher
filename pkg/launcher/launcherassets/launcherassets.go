// Package launcherassets embeds the artwork and Kiln example scenes the launcher shows, so they are there offline.
//
// Third-party models under kiln/models keep their licenses, listed in CREDITS.md and in a LICENSE.md beside each model.
package launcherassets

import (
	"embed"
	"io/fs"
)

//go:embed CREDITS.md components demos templates kiln
var files embed.FS

// FS returns the bundled files: components/, demos/ and templates/ hold the gallery covers named by ID, and kiln/ holds the example scenes with their materials and models, laid out so a scene's relative paths resolve from kiln/.
func FS() fs.FS {
	return files
}
