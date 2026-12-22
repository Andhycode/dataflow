package httpapi

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dataflow/internal/middleware"
)

const healthPingTimeout = 2 * time.Second

// Pinger adalah kebutuhan minimal health check terhadap database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewRouter membuat router Gin beserta route yang tersedia.
func NewRouter(db Pinger, authService AuthService, recordsService RecordsService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())

	// Header keamanan pada semua respons, termasuk 500 dari panic recovery.
	// Dipasang sebelum Recovery agar header tetap tersisa saat Recovery
	// menangkap panic dan menulis respons 500.
	router.Use(middleware.SecurityHeadersWithJSON())
	router.Use(gin.Recovery())

	// Batas ukuran body request untuk mencegah payload besar (DoS).
	router.Use(bodyLimitMiddleware(1 << 20)) // 1 MiB

	router.GET("/healthz", healthHandler(db))
	router.NoRoute(middleware.NotFoundHandler())

	authGroup := router.Group("/api/v1/auth")
	// Rate limiter khusus endpoint sensitif (login dan register): 10 request per menit per IP.
	authGroup.Use(middleware.NewRateLimiter(10, time.Minute).GinMiddleware())
	authGroup.POST("/register", registerHandler(authService))
	authGroup.POST("/login", loginHandler(authService))
	authGroup.GET("/me", requireAuth(authService), meHandler(authService))

	router.GET("/api/v1/records", requireAuth(authService), listRecordsHandler(recordsService))

	return router
}

func healthHandler(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthPingTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			log.Printf("healthz: ping database gagal: %v", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
				"checks": gin.H{"database": "unavailable"},
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"checks": gin.H{"database": "ok"},
		})
	}
}

// bodyLimitMiddleware membatasi ukuran body request untuk mencegah payload besar.
func bodyLimitMiddleware(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
