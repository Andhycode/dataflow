package httpapi

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"dataflow/internal/auth"
	"dataflow/internal/middleware"
)

const healthPingTimeout = 2 * time.Second

// Pinger adalah kebutuhan minimal health check terhadap database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewRouter membuat router Gin beserta route yang tersedia.
func NewRouter(db Pinger, authService AuthService, recordsService RecordsService) *gin.Engine {
	return NewRouterWithEnv(os.Getenv("APP_ENV"), DefaultFrontendDistDir, db, authService, recordsService)
}

func NewRouterWithEnv(appEnv, distDir string, db Pinger, authService AuthService, recordsService RecordsService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())

	router.Use(middleware.SecurityHeadersWithJSON())
	router.Use(middleware.NoStoreSensitiveResponses())
	router.Use(gin.Recovery())

	router.Use(bodyLimitMiddleware(1 << 20))

	router.Use(rejectParentReferences())
	router.Use(rejectAssetsDirectory())

	router.GET("/healthz", healthHandler(db))

	if appEnv == "production" {
		addStaticRoutes(router, distDir)
	} else {
		router.NoRoute(middleware.NotFoundHandler())
	}

	authGroup := router.Group("/api/v1/auth")
	authLimiter := middleware.NewRateLimiter(10, time.Minute).GinMiddleware()
	authGroup.POST("/register", authLimiter, registerHandler(authService))
	authGroup.POST("/login", authLimiter, loginHandler(authService))
	// /me tidak dibatasi rate limiter agar cek sesi normal tidak ikut
	// terhitung sebagai percobaan login/register.
	authGroup.GET("/me", requireAuth(authService), meHandler())

	router.GET("/api/v1/records",
		requireAuth(authService),
		requireRole(auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer),
		listRecordsHandler(recordsService),
	)

	router.GET("/api/v1/records/count",
		requireAuth(authService),
		requireRole(auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer),
		countRecordsHandler(recordsService),
	)

	router.GET("/api/v1/dashboard",
		requireAuth(authService),
		requireRole(auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer),
		dashboardHandler(recordsService),
	)

	recordsGroup := router.Group("/api/v1/records", requireAuth(authService))
	recordsGroup.POST("", requireRole(auth.RoleAdmin, auth.RoleOperator), createRecordsHandler(recordsService))
	recordsGroup.GET("/:id", requireRole(auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer), getRecordsHandler(recordsService))
	recordsGroup.PATCH("/:id", requireRole(auth.RoleAdmin, auth.RoleOperator), updateRecordsHandler(recordsService))
	recordsGroup.DELETE("/:id", requireRole(auth.RoleAdmin, auth.RoleOperator), deleteRecordsHandler(recordsService))

	usersGroup := router.Group("/api/v1/users")
	usersGroup.Use(requireAuth(authService), requireRole(auth.RoleAdmin))
	usersGroup.GET("", listUsersHandler(authService))
	usersGroup.PATCH("/:id/role", updateUserRoleHandler(authService))

	return router
}

func rejectAssetsDirectory() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/assets/" {
			middleware.NotFoundHandler()(c)
			c.Abort()
			return
		}
		c.Next()
	}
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
