package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS returns the embedded React console filesystem rooted at web/dist.
func DistFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
