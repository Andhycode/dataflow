package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"dataflow/internal/auth"
)

const (
	userIDContextKey   = "dataflow.user_id"
	authUserContextKey = "dataflow.auth_user"
)

// requireAuth memvalidasi JWT lalu memuat user terbaru dari database agar
// perubahan role langsung berlaku tanpa menunggu token kedaluwarsa.
func requireAuth(service AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "autentikasi diperlukan")
			return
		}

		userID, err := service.ParseToken(parts[1])
		if err != nil || userID <= 0 {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "token tidak valid")
			return
		}

		user, err := service.GetByID(c.Request.Context(), userID)
		if err != nil {
			if errors.Is(err, auth.ErrUserNotFound) {
				respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "token tidak valid")
				return
			}
			log.Printf("ambil user auth gagal: %v", err)
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			return
		}
		if user.ID <= 0 {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "token tidak valid")
			return
		}

		c.Set(userIDContextKey, userID)
		c.Set(authUserContextKey, user)
		c.Next()
	}
}

func requireRole(roles ...auth.Role) gin.HandlerFunc {
	allowed := make(map[auth.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		user, ok := currentAuthUser(c)
		if !ok {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "autentikasi diperlukan")
			return
		}
		if _, ok := allowed[user.Role]; !ok {
			respondError(c, http.StatusForbidden, "FORBIDDEN", "akses ditolak")
			return
		}
		c.Next()
	}
}

func currentAuthUser(c *gin.Context) (auth.User, bool) {
	value, exists := c.Get(authUserContextKey)
	if !exists {
		return auth.User{}, false
	}
	user, ok := value.(auth.User)
	return user, ok
}
