package static

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:css all:js all:fonts
var staticFiles embed.FS

// GetStaticFS returns the embedded static file system
func GetStaticFS() fs.FS {
	return staticFiles
}

// GetStaticHandler returns an HTTP handler for static files
func GetStaticHandler() http.Handler {
	return http.FileServer(http.FS(GetStaticFS()))
}

// GetStaticHandlerWithPrefix returns an HTTP handler with URL prefix stripping
func GetStaticHandlerWithPrefix(prefix string) http.Handler {
	return http.StripPrefix(prefix, GetStaticHandler())
}
