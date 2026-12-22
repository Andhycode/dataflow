package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// fixedWindowCounter menyimpan hitungan request dalam satu jendela waktu per kunci.
type fixedWindowCounter struct {
	count  int
	window time.Time
	mu     sync.Mutex
}

// RateLimiter adalah rate limiter fixed-window sederhana berbasis memori.
// Tidak menggunakan dependency eksternal; cukup untuk satu instance proses.
// Bucket yang kedaluwarsa dibersihkan secara lazy pada pemanggilan Allow
// agar memori tidak tumbuh tanpa batas.
type RateLimiter struct {
	mu              sync.Mutex
	buckets         map[string]*fixedWindowCounter
	limit           int
	window          time.Duration
	lastCleanup     time.Time
	cleanupInterval time.Duration
}

// NewRateLimiter membuat rate limiter dengan batas jumlah request per jendela waktu.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets:         make(map[string]*fixedWindowCounter),
		limit:           limit,
		window:          window,
		lastCleanup:     time.Now().UTC(),
		cleanupInterval: 1 * time.Minute,
	}
}

// Allow mengembalikan true bila request untuk kunci masih dalam kuota jendela waktu.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.maybeCleanup()

	now := time.Now().UTC()
	c, ok := rl.buckets[key]
	if !ok || now.Sub(c.window) >= rl.window {
		rl.buckets[key] = &fixedWindowCounter{count: 1, window: now}
		return true
	}

	c.mu.Lock()
	c.count++
	allowed := c.count <= rl.limit
	c.mu.Unlock()
	return allowed
}

// maybeCleanup menghapus bucket yang window-nya sudah kedaluwarsa.
// Dipanggil secara teratur agar memori tidak tumbuh tanpa batas.
func (rl *RateLimiter) maybeCleanup() {
	if time.Since(rl.lastCleanup) < rl.cleanupInterval {
		return
	}
	now := time.Now().UTC()
	for key, c := range rl.buckets {
		c.mu.Lock()
		expired := now.Sub(c.window) >= rl.window
		c.mu.Unlock()
		if expired {
			delete(rl.buckets, key)
		}
	}
	rl.lastCleanup = now
}

// GinMiddleware membuat Gin handler untuk rate limiting berdasarkan IP klien.
func (rl *RateLimiter) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := clientIP(c.Request)
		if !rl.Allow(key) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":    "RATE_LIMITED",
					"message": "terlalu banyak permintaan, coba lagi nanti",
				},
			})
			return
		}
		c.Next()
	}
}

// clientIP mengembalikan alamat IP klien dari RemoteAddr.
// Header X-Forwarded-For dan X-Real-IP diabaikan untuk mencegah spoofing IP.
func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// Fallback aman: gunakan RemoteAddr as-is bila parsing gagal.
		return r.RemoteAddr
	}
	if ip == "" {
		return r.RemoteAddr
	}
	return ip
}
