package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"{{.ModulePath}}/internal/web"
)

func builtFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<!doctype html><html><body>app</body></html>"),
		},
		"assets/app.abc123.js": &fstest.MapFile{
			Data: []byte("console.log('app')"),
		},
	}
}

func placeholderFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<!-- go-init placeholder -->"),
		},
	}
}

func TestHandlerSPAFallback(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		fsys       fstest.MapFS
		method     string
		path       string
		wantStatus int
		wantCT     string
		wantCache  string
	}{
		{
			name:       "serves index for root",
			fsys:       builtFS(),
			method:     http.MethodGet,
			path:       "/",
			wantStatus: http.StatusOK,
			wantCT:     "text/html; charset=utf-8",
			wantCache:  "no-cache",
		},
		{
			name:       "serves index for an extension-less route",
			fsys:       builtFS(),
			method:     http.MethodGet,
			path:       "/dashboard",
			wantStatus: http.StatusOK,
			wantCT:     "text/html; charset=utf-8",
			wantCache:  "no-cache",
		},
		{
			name:       "assets are immutably cached",
			fsys:       builtFS(),
			method:     http.MethodGet,
			path:       "/assets/app.abc123.js",
			wantStatus: http.StatusOK,
			wantCT:     "text/javascript; charset=utf-8",
			wantCache:  "public, max-age=31536000, immutable",
		},
		{
			name:       "html files are not cached",
			fsys:       builtFS(),
			method:     http.MethodGet,
			path:       "/index.html",
			wantStatus: http.StatusMovedPermanently,
			wantCache:  "no-cache",
		},
		{
			name:       "placeholder returns 503",
			fsys:       placeholderFS(),
			method:     http.MethodGet,
			path:       "/",
			wantStatus: http.StatusServiceUnavailable,
			wantCT:     "text/plain; charset=utf-8",
		},
		{
			name:       "missing asset is 404",
			fsys:       builtFS(),
			method:     http.MethodGet,
			path:       "/assets/missing.js",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "non-GET is 405",
			fsys:       builtFS(),
			method:     http.MethodPost,
			path:       "/",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			web.Handler(tt.fsys).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantCT != "" {
				if got := rec.Header().Get("Content-Type"); got != tt.wantCT {
					t.Errorf("Content-Type = %q, want %q", got, tt.wantCT)
				}
			}
			if tt.wantCache != "" {
				if got := rec.Header().Get("Cache-Control"); got != tt.wantCache {
					t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
				}
			}
		})
	}
}
