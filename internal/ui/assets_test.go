package ui_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/bluenviron/mediamtx/internal/ui"
)

func TestAssetHandler(t *testing.T) {
	h := ui.AssetHandler(fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html>UI")},
		"_app/immutable.js": {Data: []byte("export {};")},
	})

	for _, ca := range []struct {
		path   string
		accept string
		status int
		body   string
	}{
		{"/ui", "", http.StatusOK, "<!doctype html>UI"},
		{"/ui/streams/nested/cam/recordings", "text/html", http.StatusOK, "<!doctype html>UI"},
		{"/ui/_app/immutable.js", "*/*", http.StatusOK, "export {};"},
		{"/ui/_app/missing.js", "text/html", http.StatusNotFound, ""},
		{"/ui/missing.css", "text/css", http.StatusNotFound, ""},
		{"/ui/../index.html", "text/html", http.StatusNotFound, ""},
		{"/uix", "text/html", http.StatusNotFound, ""},
	} {
		t.Run(ca.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, ca.path, nil)
			req.Header.Set("Accept", ca.accept)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			require.Equal(t, ca.status, w.Code)
			if ca.body != "" {
				require.Equal(t, ca.body, w.Body.String())
			}
		})
	}
}

func TestAssetHandlerMissingBuild(t *testing.T) {
	h := ui.AssetHandler(fstest.MapFS{".gitkeep": {}})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ui", nil))
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.Contains(t, w.Body.String(), "internal/ui/build")
}
