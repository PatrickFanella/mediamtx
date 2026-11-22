package ui

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:build
var build embed.FS

func embeddedAssets() fs.FS {
	assets, _ := fs.Sub(build, "build")
	return assets
}

func serveAsset(assets fs.FS, name string, w http.ResponseWriter, r *http.Request) bool {
	file, err := assets.Open(name)
	if err != nil {
		return false
	}
	defer file.Close() //nolint:errcheck

	info, err := file.Stat()
	content, ok := file.(io.ReadSeeker)
	if err != nil || info.IsDir() || !ok {
		return false
	}

	http.ServeContent(w, r, info.Name(), info.ModTime(), content)
	return true
}

// AssetHandler serves a static UI build at /ui, with an index fallback for browser navigation.
func AssetHandler(assets fs.FS) http.Handler {
	_, indexErr := fs.Stat(assets, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		mounted := stripPrefix(r, "/ui")
		if mounted == nil {
			http.NotFound(w, r)
			return
		}

		name := strings.TrimSuffix(strings.TrimPrefix(mounted.URL.Path, "/"), "/")
		asset := name == "_app" || strings.HasPrefix(name, "_app/")
		navigation := name == "" || name == "index.html" ||
			(!asset && strings.Contains(r.Header.Get("Accept"), "text/html"))
		if name != "" && (!fs.ValidPath(name) || strings.HasPrefix(name, ".")) {
			http.NotFound(w, r)
			return
		}

		if name != "" && serveAsset(assets, name, w, r) {
			return
		}
		if navigation {
			if indexErr == nil && serveAsset(assets, "index.html", w, r) {
				return
			}
			http.Error(w, "UI build is not embedded; copy the UI build into internal/ui/build and rebuild MediaMTX",
				http.StatusServiceUnavailable)
			return
		}
		http.NotFound(w, r)
	})
}
