package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "0123456789abcdef0123456789abcdef"

func TestNewTokenManagerValidatesConfig(t *testing.T) {
	if _, err := newTokenManager("terlalu-pendek", time.Hour); err == nil {
		t.Fatal("newTokenManager() error = nil, want error untuk secret pendek")
	}
	if _, err := newTokenManager(testJWTSecret, 0); err == nil {
		t.Fatal("newTokenManager() error = nil, want error untuk TTL nol")
	}
}

func TestTokenIssueAndParse(t *testing.T) {
	manager, err := newTokenManager(testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("newTokenManager() error = %v", err)
	}

	token, expiresAt, err := manager.Issue(42)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	remaining := time.Until(expiresAt)
	if remaining < 59*time.Minute || remaining > 61*time.Minute {
		t.Errorf("masa berlaku token = %v, want sekitar 1 jam", remaining)
	}

	userID, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if userID != 42 {
		t.Errorf("Parse() userID = %d, want 42", userID)
	}

	claims := claimsFromToken(t, token)
	if claims["iss"] != jwtIssuer {
		t.Errorf("iss = %v, want %q", claims["iss"], jwtIssuer)
	}
	if claims["sub"] != "42" {
		t.Errorf("sub = %v, want 42", claims["sub"])
	}
	issuedAt, _ := claims["iat"].(float64)
	exp, _ := claims["exp"].(float64)
	if int64(exp-issuedAt) != 3600 {
		t.Errorf("exp - iat = %v, want 3600", exp-issuedAt)
	}
}

func TestTokenParseRejectsInvalidTokens(t *testing.T) {
	manager, err := newTokenManager(testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("newTokenManager() error = %v", err)
	}

	validToken, _, err := manager.Issue(7)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	otherManager, err := newTokenManager("fedcba9876543210fedcba9876543210", time.Hour)
	if err != nil {
		t.Fatalf("newTokenManager() error = %v", err)
	}
	tokenFromOtherSecret, _, err := otherManager.Issue(7)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	expired := signClaims(t, jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    jwtIssuer,
		Subject:   "7",
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	})
	wrongAlg := signClaims(t, jwt.SigningMethodHS512, jwt.RegisteredClaims{
		Issuer:    jwtIssuer,
		Subject:   "7",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	wrongIssuer := signClaims(t, jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "lain",
		Subject:   "7",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	noExpiry := signClaims(t, jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:   jwtIssuer,
		Subject:  "7",
		IssuedAt: jwt.NewNumericDate(time.Now()),
	})

	tests := []struct {
		name  string
		token string
	}{
		{name: "secret berbeda", token: tokenFromOtherSecret},
		{name: "token diubah", token: validToken + "x"},
		{name: "kedaluwarsa", token: expired},
		{name: "algoritma salah", token: wrongAlg},
		{name: "issuer salah", token: wrongIssuer},
		{name: "tanpa exp", token: noExpiry},
		{name: "kosong", token: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := manager.Parse(tt.token); err == nil {
				t.Fatal("Parse() error = nil, want error")
			}
		})
	}
}

func TestNewServiceValidatesConfig(t *testing.T) {
	if _, err := NewService(nil, "pendek", time.Hour); err == nil {
		t.Fatal("NewService() error = nil, want error untuk secret pendek")
	}
	if _, err := NewService(nil, strings.Repeat("a", 32), -time.Minute); err == nil {
		t.Fatal("NewService() error = nil, want error untuk TTL negatif")
	}
}

func TestRegisterRejectsInvalidInputBeforeDatabase(t *testing.T) {
	service := &Service{}

	if _, err := service.Register(context.Background(), "bukan-email", "rahasia123"); !errors.Is(err, ErrInvalidEmail) {
		t.Errorf("Register() error = %v, want ErrInvalidEmail", err)
	}
	if _, err := service.Register(context.Background(), "user@example.com", "pendek"); !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("Register() error = %v, want ErrInvalidPassword", err)
	}
}

func signClaims(t *testing.T, method jwt.SigningMethod, claims jwt.RegisteredClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}
	return signed
}

func claimsFromToken(t *testing.T, token string) map[string]any {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token tidak memiliki 3 bagian")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("unmarshal claims: %v", err)
	}
	return claims
}
