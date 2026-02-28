package handler

import (
	"io/fs"
	"net/http"
)

// PageHandler serves templ-rendered HTML pages.
// For now, serves the SPA shell via static files since templ is the next step.
type PageHandler struct {
	staticFS fs.FS
}

func NewPageHandler(staticFS fs.FS) *PageHandler {
	return &PageHandler{staticFS: staticFS}
}

func (h *PageHandler) ServeSPA(w http.ResponseWriter, r *http.Request) {
	// Serve index.html for all page routes (SPA-like with Alpine.js)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data, err := fs.ReadFile(h.staticFS, "index.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Write(data)
}
