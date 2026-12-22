package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders menambahkan header keamanan HTTP pada setiap respons.
// Header yang ditambahkan tidak mengganggu operasi SPA same-origin.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")

		c.Next()
	}
}

func IsAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

// ensureContentTypeJSON memastikan respons JSON untuk endpoint API.
func ensureContentTypeJSON(c *gin.Context) {
	if IsAPIPath(c.Request.URL.Path) {
		c.Header("Content-Type", "application/json; charset=utf-8")
	}
}

// SecurityHeadersWithJSON menggabungkan SecurityHeaders dengan penegakan
// Content-Type JSON untuk endpoint API (kecuali healthz).
func SecurityHeadersWithJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		SecurityHeaders()(c)
		ensureContentTypeJSON(c)
		c.Next()
	}
}

// NotFoundHandler mengembalikan respons JSON 404 agar tidak ada HTML default Gin yang bocor.
func NotFoundHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"code":    "NOT_FOUND",
				"message": "endpoint tidak ditemukan",
			},
		})
	}
}
