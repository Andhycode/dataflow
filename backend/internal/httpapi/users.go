package httpapi

import (
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"dataflow/internal/auth"
)

const (
	defaultUsersLimit   = 20
	maxUsersLimit       = 100
	maxUserCursorLength = 128
)

func parseUsersListQuery(c *gin.Context) (int, int64, bool) {
	limit := defaultUsersLimit
	if rawLimit, exists := c.GetQuery("limit"); exists {
		parsed, err := strconv.Atoi(strings.TrimSpace(rawLimit))
		if err != nil || parsed < 1 || parsed > maxUsersLimit {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "limit harus 1-100")
			return 0, 0, false
		}
		limit = parsed
	}

	var afterID int64
	if rawCursor, exists := c.GetQuery("cursor"); exists {
		rawCursor = strings.TrimSpace(rawCursor)
		if rawCursor == "" || len(rawCursor) > maxUserCursorLength {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "cursor tidak valid")
			return 0, 0, false
		}
		decoded, err := base64.RawURLEncoding.DecodeString(rawCursor)
		if err != nil {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "cursor tidak valid")
			return 0, 0, false
		}
		parsed, err := strconv.ParseInt(string(decoded), 10, 64)
		if err != nil || parsed <= 0 {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "cursor tidak valid")
			return 0, 0, false
		}
		afterID = parsed
	}

	return limit, afterID, true
}

func encodeUsersCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func listUsersHandler(service AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, afterID, ok := parseUsersListQuery(c)
		if !ok {
			return
		}

		result, err := service.ListUsers(c.Request.Context(), limit, afterID)
		if err != nil {
			log.Printf("list users gagal: %v", err)
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			return
		}

		data := result.Users
		if data == nil {
			data = []auth.User{}
		}

		var nextCursor string
		if result.HasMore && len(data) > 0 {
			nextCursor = encodeUsersCursor(data[len(data)-1].ID)
		}

		c.JSON(http.StatusOK, gin.H{
			"data": data,
			"page": gin.H{
				"limit":       limit,
				"has_more":    result.HasMore,
				"next_cursor": nextCursor,
			},
		})
	}
}

type updateUserRoleRequest struct {
	Role string `json:"role"`
}

func updateUserRoleHandler(service AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || targetID <= 0 {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "id user tidak valid")
			return
		}

		var req updateUserRoleRequest
		if !bindJSON(c, &req) {
			return
		}

		role, err := auth.ParseRole(strings.TrimSpace(req.Role))
		if err != nil {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", auth.ErrInvalidRole.Error())
			return
		}

		user, err := service.UpdateUserRole(c.Request.Context(), targetID, role)
		if err != nil {
			switch {
			case errors.Is(err, auth.ErrInvalidRole):
				respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", auth.ErrInvalidRole.Error())
			case errors.Is(err, auth.ErrUserNotFound):
				respondError(c, http.StatusNotFound, "USER_NOT_FOUND", "user tidak ditemukan")
			case errors.Is(err, auth.ErrLastAdmin):
				respondError(c, http.StatusConflict, "LAST_ADMIN", "admin terakhir tidak dapat diturunkan")
			default:
				log.Printf("ubah role user gagal: %v", err)
				respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": user})
	}
}
