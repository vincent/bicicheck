package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestSPAHandler(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":           {Data: []byte("<html>app</html>")},
		"assets/a-1.js":        {Data: []byte("js")},
		"sw.js":                {Data: []byte("sw")},
		"manifest.webmanifest": {Data: []byte("{}")},
	}
	h := SPAHandler(fsys)
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w
	}
	if w := get("/b/1234"); w.Code != 200 || w.Body.String() != "<html>app</html>" {
		t.Errorf("client route should serve index.html, got %d %q", w.Code, w.Body.String())
	}
	if w := get("/"); w.Code != 200 {
		t.Errorf("/ got %d", w.Code)
	}
	w := get("/assets/a-1.js")
	if w.Body.String() != "js" || w.Header().Get("Cache-Control") == "" {
		t.Errorf("asset: %q cache=%q", w.Body.String(), w.Header().Get("Cache-Control"))
	}
	if w := get("/assets/missing.js"); w.Code != http.StatusNotFound {
		t.Errorf("missing asset should 404, got %d", w.Code)
	}
	if w := get("/sw.js"); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("sw.js must revalidate, got %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
	if w := get("/manifest.webmanifest"); w.Header().Get("Content-Type") != "application/manifest+json" {
		t.Errorf("manifest type: %q", w.Header().Get("Content-Type"))
	}
	if w := get("/api/nope"); w.Code != http.StatusNotFound {
		t.Errorf("unknown api path: got %d", w.Code)
	}
}
