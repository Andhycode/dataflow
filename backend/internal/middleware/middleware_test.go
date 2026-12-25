package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterAllowsWithinLimit(t *testing.T) {
	rl := NewRateLimiter(3, time.Minute)

	for i := 0; i < 3; i++ {
		if !rl.Allow("ip-1") {
			t.Fatalf("request %d seharusnya diizinkan", i+1)
		}
	}
}

func TestRateLimiterBlocksBeyondLimit(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)

	if !rl.Allow("ip-1") || !rl.Allow("ip-1") {
		t.Fatalf("dua request pertama seharusnya diizinkan")
	}
	if rl.Allow("ip-1") {
		t.Errorf("request ketiga seharusnya diblokir")
	}
}

func TestRateLimiterDifferentKeys(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)

	if !rl.Allow("ip-1") {
		t.Fatalf("ip-1 seharusnya diizinkan")
	}
	if rl.Allow("ip-1") {
		t.Errorf("ip-1 request kedua seharusnya diblokir")
	}
	if !rl.Allow("ip-2") {
		t.Errorf("ip-2 seharusnya diizinkan (kunci berbeda)")
	}
}

func TestRateLimiterWindowReset(t *testing.T) {
	rl := NewRateLimiter(1, 10*time.Millisecond)

	if !rl.Allow("ip-1") {
		t.Fatalf("request pertama seharusnya diizinkan")
	}
	if rl.Allow("ip-1") {
		t.Errorf("request segera setelahnya seharusnya diblokir")
	}

	time.Sleep(20 * time.Millisecond)
	if !rl.Allow("ip-1") {
		t.Errorf("setelah jendela waktu habis, request seharusnya diizinkan lagi")
	}
}

func TestRateLimiterGinMiddleware(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)
	mw := rl.GinMiddleware()

	next := func(c *gin.Context) {
		c.Status(http.StatusOK)
	}
	chained := func(c *gin.Context) {
		mw(c)
		if c.IsAborted() {
			return
		}
		next(c)
	}

	// Request pertama: 200
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.RemoteAddr = "10.0.0.1"
	chained(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	// Request kedua: 429
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.RemoteAddr = "10.0.0.1"
	chained(c)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d (body=%s)", w.Code, http.StatusTooManyRequests, w.Body.String())
	}
}

func TestSecurityHeaders(t *testing.T) {
	mw := SecurityHeaders()

	next := func(c *gin.Context) {
		c.Status(http.StatusOK)
		c.Writer.Write([]byte("ok"))
	}
	chained := func(c *gin.Context) {
		mw(c)
		next(c)
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	chained(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	expected := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for key, want := range expected {
		if got := w.Header().Get(key); got != want {
			t.Errorf("header %s = %q, want %q", key, got, want)
		}
	}

	csp := w.Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Errorf("Content-Security-Policy tidak diset")
	}
}

func TestSecurityHeadersWithJSONSetsContentTypeBeforeDownstream(t *testing.T) {
	router := gin.New()
	router.Use(SecurityHeadersWithJSON())
	router.GET("/api/v1/raw", func(c *gin.Context) {
		if got := c.Writer.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Errorf("Content-Type sebelum handler = %q, want application/json; charset=utf-8", got)
		}
		c.Status(http.StatusOK)
		_, _ = c.Writer.Write([]byte(`{"ok":true}`))
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/raw", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type respons = %q, want application/json; charset=utf-8", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestNotFoundHandler(t *testing.T) {
	handler := NotFoundHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/tidak-ada", nil)
	handler(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
	body := w.Body.String()
	for _, substr := range []string{"NOT_FOUND", "endpoint tidak ditemukan"} {
		if !contains(body, substr) {
			t.Errorf("body tidak mengandung %q: %s", substr, body)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || (func() bool {
		for i := 0; i+len(substr) <= len(s); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	})())
}

func TestRateLimiterBucketEviction(t *testing.T) {
	rl := NewRateLimiter(1, 10*time.Millisecond)
	rl.cleanupInterval = time.Minute // nonaktif otomatis, kita panggil Allow untuk trigger

	// Buat beberapa bucket dengan window lama.
	old := time.Now().UTC().Add(-2 * rl.window)
	if !rl.Allow("ip-old-1") {
		t.Fatal("ip-old-1 seharusnya diizinkan")
	}
	if !rl.Allow("ip-old-2") {
		t.Fatal("ip-old-2 seharusnya diizinkan")
	}

	// Paksa window jadi lama pada bucket yang sudah ada.
	rl.mu.Lock()
	if c, ok := rl.buckets["ip-old-1"]; ok {
		c.mu.Lock()
		c.window = old
		c.mu.Unlock()
	}
	if c, ok := rl.buckets["ip-old-2"]; ok {
		c.mu.Lock()
		c.window = old
		c.mu.Unlock()
	}
	rl.mu.Unlock()

	// Request baru untuk IP berbeda harus memicu cleanup (interval 1 menit, tapi
	// kita set lastCleanup lama untuk memaksa cleanup).
	rl.mu.Lock()
	rl.lastCleanup = time.Now().UTC().Add(-2 * rl.cleanupInterval)
	rl.mu.Unlock()

	if !rl.Allow("ip-new") {
		t.Fatal("ip-new seharusnya diizinkan")
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()
	if _, ok := rl.buckets["ip-old-1"]; ok {
		t.Errorf("bucket ip-old-1 seharusnya telah dibersihkan")
	}
	if _, ok := rl.buckets["ip-old-2"]; ok {
		t.Errorf("bucket ip-old-2 seharusnya telah dibersihkan")
	}
	if _, ok := rl.buckets["ip-new"]; !ok {
		t.Errorf("bucket ip-new seharusnya masih ada")
	}
}

func TestSecurityHeadersOnPanic(t *testing.T) {
	router := gin.New()
	router.Use(SecurityHeaders())
	router.Use(gin.Recovery())
	router.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	expected := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for key, want := range expected {
		if got := w.Header().Get(key); got != want {
			t.Errorf("header %s = %q, want %q", key, got, want)
		}
	}

	csp := w.Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Errorf("Content-Security-Policy tidak diset")
	}
	if _, ok := w.Header()["X-Xss-Protection"]; ok {
		t.Errorf("X-XSS-Protection tidak boleh diset (deprecated)")
	}
}

func TestNoStoreSensitiveResponses(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "auth login", path: "/api/v1/auth/login", want: "no-store"},
		{name: "auth register", path: "/api/v1/auth/register", want: "no-store"},
		{name: "auth me", path: "/api/v1/auth/me", want: "no-store"},
		{name: "users list", path: "/api/v1/users", want: "no-store"},
		{name: "users role", path: "/api/v1/users/12/role", want: "no-store"},
		{name: "records", path: "/api/v1/records", want: ""},
		{name: "healthz", path: "/healthz", want: ""},
		{name: "static root", path: "/", want: ""},
		{name: "static asset", path: "/assets/index.js", want: ""},
		{name: "auth prefix mirip", path: "/api/v1/authx", want: ""},
		{name: "users prefix mirip", path: "/api/v1/usersx", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, tt.path, nil)
			NoStoreSensitiveResponses()(c)
			if got := w.Header().Get("Cache-Control"); got != tt.want {
				t.Errorf("Cache-Control untuk %s = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
