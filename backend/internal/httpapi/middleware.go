package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const userIDContextKey = "dataflow.user_id"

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

		c.Set(userIDContextKey, userID)
		c.Next()
	}
}
