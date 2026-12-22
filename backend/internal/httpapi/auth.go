package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"dataflow/internal/auth"
)

const authRequestBodyLimit = 4096

// AuthService adalah kebutuhan minimal route autentikasi dan manajemen user.
type AuthService interface {
	Register(ctx context.Context, email, password string) (auth.User, error)
	Login(ctx context.Context, email, password string) (auth.LoginResult, error)
	GetByID(ctx context.Context, id int64) (auth.User, error)
	ParseToken(token string) (int64, error)
	ListUsers(ctx context.Context, limit int, afterID int64) (auth.UserListResult, error)
	UpdateUserRole(ctx context.Context, targetID int64, role auth.Role) (auth.User, error)
}

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func registerHandler(service AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req authRequest
		if !bindJSON(c, &req) {
			return
		}

		user, err := service.Register(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			switch {
			case errors.Is(err, auth.ErrInvalidEmail):
				respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "format email tidak valid")
			case errors.Is(err, auth.ErrInvalidPassword):
				respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "password harus 8-72 byte")
			case errors.Is(err, auth.ErrEmailTaken):
				respondError(c, http.StatusConflict, "EMAIL_TAKEN", "email sudah terdaftar")
			default:
				log.Printf("register gagal: %v", err)
				respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			}
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": user})
	}
}

func loginHandler(service AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req authRequest
		if !bindJSON(c, &req) {
			return
		}

		result, err := service.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			switch {
			case errors.Is(err, auth.ErrInvalidEmail):
				respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "format email tidak valid")
			case errors.Is(err, auth.ErrInvalidCredentials):
				respondError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "email atau password salah")
			default:
				log.Printf("login gagal: %v", err)
				respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"token":      result.Token,
				"token_type": "Bearer",
				"expires_at": result.ExpiresAt,
				"user": gin.H{
					"id":    result.User.ID,
					"email": result.User.Email,
					"role":  result.User.Role,
				},
			},
		})
	}
}

func meHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentAuthUser(c)
		if !ok || user.ID <= 0 {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "autentikasi diperlukan")
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": user})
	}
}

func bindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, authRequestBodyLimit)
	if err := c.ShouldBindJSON(dst); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			respondError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "body request terlalu besar")
			return false
		}
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "body JSON tidak valid")
		return false
	}
	return true
}

func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
