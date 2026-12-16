package api

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func init() {
	// distroless has no mime table; browsers want this type for the manifest.
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// SPAHandler serves files from fsys and falls back to index.html for
// client-side routes (e.g. /b/1234). Unknown /api paths stay 404.
func SPAHandler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if st, err := fs.Stat(fsys, name); err != nil || st.IsDir() {
			if path.Ext(name) != "" {
				http.NotFound(w, r) // a missing file, not a client route
				return
			}
			if _, err := fs.Stat(fsys, "index.html"); err != nil {
				http.Error(w, "frontend not built", http.StatusServiceUnavailable)
				return
			}
			// index.html must always revalidate; hashed assets are immutable.
			w.Header().Set("Cache-Control", "no-cache")
			r.URL.Path = "/"
		} else if name == "sw.js" || name == "manifest.webmanifest" {
			w.Header().Set("Cache-Control", "no-cache") // a stale service worker would block updates
		} else if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
