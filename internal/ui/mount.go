package ui

import (
	"net/http"
	"strings"

	"github.com/bluenviron/mediamtx/internal/protocols/httpp"
)

func stripPrefix(r *http.Request, prefix string) *http.Request {
	p, ok := strings.CutPrefix(r.URL.Path, prefix)
	if !ok || (p != "" && !strings.HasPrefix(p, "/")) {
		return nil
	}

	u := *r.URL
	u.Path = p
	if u.Path == "" {
		u.Path = "/"
	}
	if u.RawPath != "" {
		u.RawPath, ok = strings.CutPrefix(u.RawPath, prefix)
		if !ok || (u.RawPath != "" && !strings.HasPrefix(u.RawPath, "/")) {
			return nil
		}
	}

	r = httpp.WithPathPrefix(r, prefix)
	r.URL = &u
	return r
}

func mount(prefix string, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mounted := stripPrefix(r, prefix)
		if mounted == nil {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(&locationWriter{ResponseWriter: w, prefix: prefix}, mounted)
	})
}

func mountMoQWebTransport(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect && strings.HasPrefix(r.URL.Path, "/moq/") {
			if mounted := stripPrefix(r, "/moq"); mounted != nil && mounted.URL.Path != "/" {
				handler.ServeHTTP(w, mounted)
				return
			}
		}
		http.NotFound(w, r)
	})
}

func applicationHandler(routes map[string]http.Handler) http.Handler {
	assets := AssetHandler(embeddedAssets())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Location", "/ui")
			w.WriteHeader(http.StatusFound)
			return
		}

		segment, _, _ := strings.Cut(r.URL.Path[1:], "/")
		if segment == "ui" {
			assets.ServeHTTP(w, r)
			return
		}
		if handler := routes[segment]; handler != nil {
			handler.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

type locationWriter struct {
	http.ResponseWriter
	prefix string
	wrote  bool
}

func (w *locationWriter) WriteHeader(statusCode int) {
	if !w.wrote && statusCode >= 200 {
		w.wrote = true
		header := w.Header()
		location := header.Get("Location")
		if strings.HasPrefix(location, "/") && !strings.HasPrefix(location, "//") &&
			!strings.HasPrefix(location, `/\`) {
			header.Set("Location", w.prefix+location)
		}
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *locationWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (w *locationWriter) Flush() {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	http.NewResponseController(w.ResponseWriter).Flush() //nolint:errcheck
}

func (w *locationWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
