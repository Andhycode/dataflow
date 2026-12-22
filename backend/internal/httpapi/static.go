package httpapi

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"dataflow/internal/middleware"
)

const DefaultFrontendDistDir = "../frontend/dist"

var staticFileExtensions = map[string]struct{}{
	".css":   {},
	".eot":   {},
	".gif":   {},
	".ico":   {},
	".jpeg":  {},
	".jpg":   {},
	".js":    {},
	".json":  {},
	".map":   {},
	".mjs":   {},
	".pdf":   {},
	".png":   {},
	".svg":   {},
	".txt":   {},
	".wasm":  {},
	".webp":  {},
	".woff":  {},
	".woff2": {},
	".ttf":   {},
}

func addStaticRoutes(router *gin.Engine, distDir string) {
	indexFile := filepath.Join(distDir, "index.html")
	info, err := os.Stat(indexFile)
	if err != nil || info.IsDir() {
		log.Printf("DATAFLOW ERROR: frontend index.html tidak ditemukan di %s: %v. Jalankan `npm run build` di frontend/ sebelum backend production; SPA dan aset tidak akan disajikan.", distDir, err)
		router.NoRoute(middleware.NotFoundHandler())
		return
	}

	assetsDir := filepath.Join(distDir, "assets")
	if _, err := os.Stat(assetsDir); err != nil {
		log.Printf("DATAFLOW ERROR: direktori aset frontend tidak ditemukan di %s: %v. Backend production tidak menyajikan SPA agar halaman tidak memuat aset yang hilang.", assetsDir, err)
		router.NoRoute(middleware.NotFoundHandler())
		return
	}

	notFoundAsset := func(c *gin.Context) {
		middleware.NotFoundHandler()(c)
	}
	router.GET("/assets", notFoundAsset)
	router.HEAD("/assets", notFoundAsset)
	router.Static("/assets", assetsDir)

	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if middleware.IsAPIPath(path) || strings.HasPrefix(path, "/assets/") || hasStaticExtension(path) {
			middleware.NotFoundHandler()(c)
			return
		}
		c.File(indexFile)
	})
}

func hasStaticExtension(path string) bool {
	_, ok := staticFileExtensions[strings.ToLower(filepath.Ext(path))]
	return ok
}

func rejectParentReferences() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, segment := range strings.Split(c.Request.URL.Path, "/") {
			if segment == ".." {
				middleware.NotFoundHandler()(c)
				return
			}
		}
		c.Next()
	}
}
