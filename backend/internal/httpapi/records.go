package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dataflow/internal/records"
)

const recordsQueryTimeout = 3 * time.Second
const recordsCountTimeout = 10 * time.Second

// RecordsService adalah kebutuhan minimal route records dan dashboard.
type RecordsService interface {
	List(ctx context.Context, params records.ListParams) (records.ListResult, error)
	Count(ctx context.Context, params records.CountParams) (int64, error)
	Dashboard(ctx context.Context) (records.DashboardResult, error)
}

func listRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		params, err := records.ParseParams(c.Request.URL.Query())
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), recordsQueryTimeout)
		defer cancel()

		result, err := service.List(ctx, params)
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		data := result.Records
		if data == nil {
			data = []records.Record{}
		}

		c.JSON(http.StatusOK, gin.H{
			"data": data,
			"page": gin.H{
				"limit":            params.Limit,
				"has_more_forward": result.HasMoreForward,
				"has_more_reverse": result.HasMoreReverse,
				"next_cursor":      result.NextCursor,
				"prev_cursor":      result.PrevCursor,
			},
		})
	}
}

func countRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		params, err := records.ParseCountParams(c.Request.URL.Query())
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), recordsCountTimeout)
		defer cancel()

		count, err := service.Count(ctx, params)
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"count": count,
		})
	}
}

func respondRecordsError(c *gin.Context, err error) {
	var validationErr *records.ValidationError
	if errors.As(err, &validationErr) {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", validationErr.Message)
		return
	}

	var pageErr *records.PageError
	if errors.As(err, &pageErr) {
		code := "PAGE_ANCHORS_UNAVAILABLE"
		switch pageErr.Kind {
		case records.PageErrorGenerationUnavailable:
			code = "PAGE_GENERATION_UNAVAILABLE"
		case records.PageErrorAnchorNotFound:
			code = "PAGE_ANCHOR_NOT_FOUND"
		case records.PageErrorInvalidAnchorCursor:
			code = "PAGE_ANCHOR_INVALID"
		case records.PageErrorMetadataInconsistent:
			code = "PAGE_GENERATION_INVALID"
		}
		log.Printf("direct page records gagal (%s): %v", pageErr.Kind, pageErr)
		respondError(c, http.StatusServiceUnavailable, code, pageErr.Message)
		return
	}

	log.Printf("list records gagal: %v", err)
	respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
}
