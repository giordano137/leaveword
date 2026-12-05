// Package dashboardui serves the dashboard. It is static files that only use
// the admin API, so another directory can take its place (ADR 0013). Build the
// embedded one before the server with "pnpm run build" in dashboard/.
package dashboardui

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Nothing from other origins, no inline script or style, no framing.
const policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; font-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// Handler returns what the setting asks for: the embedded dashboard when empty,
// the files of a directory, or nil for "off" and for a build without it.
func Handler(setting string) (http.Handler, error) {
	switch setting {
	case "off":
		return nil, nil
	case "":
		files, err := fs.Sub(dist, "dist")
		if err != nil {
			return nil, err
		}
		if _, err := fs.Stat(files, "index.html"); err != nil {
			return nil, nil
		}
		return serve(files), nil
	}
	// A root, so that links inside the directory cannot lead out of it.
	root, err := os.OpenRoot(setting)
	if err != nil {
		return nil, err
	}
	if _, err := root.Stat("index.html"); err != nil {
		return nil, errors.New("the directory has no index.html")
	}
	return serve(root.FS()), nil
}

// serve answers "/" and files below "assets/", never a listing.
func serve(files fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		// Browsers ignore this over plain HTTP. Only this host, not its subdomains.
		h.Set("Strict-Transport-Security", "max-age=31536000")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")

		name := strings.TrimPrefix(r.URL.Path, "/")
		switch {
		case name == "":
			name = "index.html"
			h.Set("Cache-Control", "no-cache")
		case strings.HasPrefix(name, "assets/") && fs.ValidPath(name):
			// The name of a built file changes with its content.
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		default:
			http.NotFound(w, r)
			return
		}
		info, err := fs.Stat(files, name)
		if err != nil || !info.Mode().IsRegular() {
			h.Del("Cache-Control")
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, files, name)
	})
}
