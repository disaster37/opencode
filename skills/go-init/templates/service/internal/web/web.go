// Package web serves the embedded single-page UI. The Nuxt build in web/
// emits .output/public, which web/scripts/copy-to-static.mjs copies to
// internal/web/static; the embed directive below bakes it into the binary.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// The "all:" prefix embeds every file under static/ — including files and
// directories whose names start with "_" or "." at any depth. Vite emits
// content-hashed chunks such as assets/_LzBFbKv.js; a plain "static/*"
// directive would silently skip them, and the server would then answer with
// the SPA fallback (text/html) for a missing chunk, breaking dynamic imports.
//
//go:embed all:static
var spaAssets embed.FS

// placeholderMarker marks the checked-in static/index.html. A build that
// replaces it clears the marker; until then the UI is treated as not built.
const placeholderMarker = "<!-- go-init placeholder"

const notBuiltMessage = "UI not built — run `npm --prefix web run build` or `dagger call <app> ci`.\n"

// SPAHandler serves the embedded UI with SPA fallback semantics.
func SPAHandler() http.Handler {
	sub, err := fs.Sub(spaAssets, "static")
	if err != nil {
		return notBuiltHandler()
	}
	return Handler(sub)
}

// Handler serves the SPA from fsys. It is exported so tests can drive it with
// an fstest.MapFS instead of the production embed.
func Handler(fsys fs.FS) http.Handler {
	if !isBuilt(fsys) {
		return notBuiltHandler()
	}
	return &spaHandler{fileServer: http.FileServer(http.FS(fsys))}
}

// notBuiltHandler answers every request with a 503 explaining how to build the UI.
func notBuiltHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(notBuiltMessage))
	})
}

// isBuilt reports whether index.html exists and lacks the placeholder marker.
func isBuilt(fsys fs.FS) bool {
	data, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		return false
	}
	return !strings.Contains(string(data), placeholderMarker)
}

type spaHandler struct {
	fileServer http.Handler
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	switch {
	case strings.HasPrefix(path, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		h.fileServer.ServeHTTP(w, r)
		return
	case path != "" && !strings.Contains(baseName(path), "."):
		// Extension-less paths are client-side routes: serve index.html.
		r.URL.Path = "/"
	}

	w.Header().Set("Cache-Control", "no-cache")
	h.fileServer.ServeHTTP(w, r)
}

func baseName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}
