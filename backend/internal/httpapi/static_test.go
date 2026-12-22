package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const staticIndexFixture = "<!doctype html><html><body>dataflow-static-test</body></html>"

func writeStaticFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatalf("buat direktori assets: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(staticIndexFixture), 0o644); err != nil {
		t.Fatalf("tulis index.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log('static')"), 0o644); err != nil {
		t.Fatalf("tulis assets/app.js: %v", err)
	}
	return dir
}

func newStaticTestRouter(t *testing.T, appEnv, distDir string) *gin.Engine {
	t.Helper()
	return NewRouterWithEnv(appEnv, distDir, fakePinger{}, &fakeAuthService{}, nil)
}

func TestStaticProductionServesSPAAssetsAndJSON404(t *testing.T) {
	router := newStaticTestRouter(t, "production", writeStaticFixture(t))

	tests := []struct {
		path        string
		status      int
		contentType string
		body        string
	}{
		{path: "/", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/app", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/foundation", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/login", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/register", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/some/client/route", status: 200, contentType: "text/html", body: staticIndexFixture},
		{path: "/assets/app.js", status: 200, contentType: "text/javascript", body: "console.log('static')"},
		{path: "/api", status: 404, contentType: "application/json", body: ""},
		{path: "/api/v1/nope", status: 404, contentType: "application/json", body: ""},
		{path: "/assets", status: 404, contentType: "application/json", body: ""},
		{path: "/assets/", status: 404, contentType: "application/json", body: ""},
		{path: "/assets/missing.js", status: 404, contentType: "application/json", body: ""},
		{path: "/assets/../index.html", status: 404, contentType: "application/json", body: ""},
		{path: "/assets/../../etc/passwd", status: 404, contentType: "application/json", body: ""},
		{path: "/../etc/passwd", status: 404, contentType: "application/json", body: ""},
		{path: "/missing.js", status: 404, contentType: "application/json", body: ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, tt.contentType) {
				t.Fatalf("Content-Type = %q, want prefix %q", contentType, tt.contentType)
			}
			body := rec.Body.String()
			if tt.path == "/assets/app.js" {
				if body != tt.body {
					t.Fatalf("body = %q, want %q", body, tt.body)
				}
				return
			}
			if tt.status == 200 {
				if body != tt.body {
					t.Fatalf("body = %q, want SPA index.html", body)
				}
				return
			}
			if body == staticIndexFixture {
				t.Fatalf("response 404 tidak boleh berisi index.html")
			}
			if !strings.Contains(body, "NOT_FOUND") {
				t.Fatalf("body 404 JSON tidak dihasilkan: %q", body)
			}
			for _, header := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy", "Referrer-Policy"} {
				if rec.Header().Get(header) == "" {
					t.Fatalf("header keamanan %s hilang", header)
				}
			}
		})
	}
}

func TestStaticAssetsDirectoryIsNotListed(t *testing.T) {
	router := newStaticTestRouter(t, "production", writeStaticFixture(t))

	for _, path := range []string{"/assets/", "/assets/missing.js"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if rec.Body.String() == staticIndexFixture {
				t.Fatalf("response 404 tidak boleh berisi index.html")
			}
			if strings.Contains(rec.Body.String(), "app.js") {
				t.Fatalf("directory listing terdeteksi: %q", rec.Body.String())
			}
		})
	}
}

func TestStaticDisabledInDevelopment(t *testing.T) {
	router := newStaticTestRouter(t, "development", writeStaticFixture(t))

	for _, path := range []string{"/", "/app", "/assets/app.js", "/api/v1/nope"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 di development", rec.Code)
			}
			if rec.Body.String() == staticIndexFixture {
				t.Fatalf("development tidak boleh menyajikan frontend dist")
			}
			if !strings.Contains(rec.Body.String(), "NOT_FOUND") {
				t.Fatalf("response 404 JSON tidak dihasilkan: %q", rec.Body.String())
			}
		})
	}
}

func TestStaticProductionMissingDist(t *testing.T) {
	router := newStaticTestRouter(t, "production", t.TempDir())

	for _, path := range []string{"/", "/app", "/assets/app.js", "/api/v1/nope"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 saat dist tidak tersedia", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "NOT_FOUND") {
				t.Fatalf("response 404 JSON tidak dihasilkan: %q", rec.Body.String())
			}
		})
	}
}

func TestStaticProductionMissingAssets(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(staticIndexFixture), 0o644); err != nil {
		t.Fatalf("tulis index.html: %v", err)
	}

	router := newStaticTestRouter(t, "production", dir)

	for _, path := range []string{"/", "/app", "/assets/app.js", "/api/v1/nope"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 saat dist tidak lengkap", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "NOT_FOUND") {
				t.Fatalf("response 404 JSON tidak dihasilkan: %q", rec.Body.String())
			}
		})
	}
}
