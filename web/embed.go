package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// Dist returns the built frontend (web/dist) for the HTTP server to embed.
func Dist() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
