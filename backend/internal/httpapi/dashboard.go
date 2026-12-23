package httpapi

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dataflow/internal/records"
)

// Agregasi dashboard bisa mencapai ~9 detik saat cache disk dingin pada
// dataset benchmark; timeout diberi ruang agar request pertama tetap selesai.
const dashboardQueryTimeout = 15 * time.Second

func dashboardHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			log.Printf("dashboard gagal: records service tidak tersedia")
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), dashboardQueryTimeout)
		defer cancel()

		result, err := service.Dashboard(ctx)
		if err != nil {
			log.Printf("dashboard gagal: %v", err)
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			return
		}

		if result.Categories == nil {
			result.Categories = []records.CategoryCount{}
		}
		if result.Statuses == nil {
			result.Statuses = []records.StatusCount{}
		}
		if result.RecentRecords == nil {
			result.RecentRecords = []records.Record{}
		}

		c.JSON(http.StatusOK, gin.H{"data": result})
	}
}
