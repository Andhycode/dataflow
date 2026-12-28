package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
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

	Create(ctx context.Context, params records.CreateParams) (records.Record, error)
	Get(ctx context.Context, id int64) (records.Record, error)
	Update(ctx context.Context, id int64, params records.UpdateParams) (records.Record, error)
	Delete(ctx context.Context, id int64) error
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

func createRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		var params records.CreateParams
		if err := c.ShouldBindJSON(&params); err != nil {
			respondRecordsError(c, records.NewValidationError("body request tidak valid"))
			return
		}

		record, err := service.Create(c.Request.Context(), params)
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": record})
	}
}

func getRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		id, err := parseRecordID(c.Param("id"))
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		record, err := service.Get(c.Request.Context(), id)
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": record})
	}
}

func updateRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		id, err := parseRecordID(c.Param("id"))
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		var params records.UpdateParams
		if err := c.ShouldBindJSON(&params); err != nil {
			respondRecordsError(c, records.NewValidationError("body request tidak valid"))
			return
		}

		record, err := service.Update(c.Request.Context(), id, params)
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": record})
	}
}

func deleteRecordsHandler(service RecordsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			respondRecordsError(c, errors.New("records service tidak tersedia"))
			return
		}

		id, err := parseRecordID(c.Param("id"))
		if err != nil {
			respondRecordsError(c, err)
			return
		}

		if err := service.Delete(c.Request.Context(), id); err != nil {
			respondRecordsError(c, err)
			return
		}

		c.Status(http.StatusNoContent)
	}
}

func parseRecordID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, records.NewValidationError("id record tidak valid")
	}
	return id, nil
}

func respondRecordsError(c *gin.Context, err error) {
	var validationErr *records.ValidationError
	if errors.As(err, &validationErr) {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", validationErr.Message)
		return
	}

	var notFoundErr *records.NotFoundError
	if errors.As(err, &notFoundErr) {
		respondError(c, http.StatusNotFound, "NOT_FOUND", notFoundErr.Error())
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
