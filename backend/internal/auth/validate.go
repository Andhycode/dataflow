package auth

import (
	"errors"
	"net/mail"
	"strings"
)

const (
	minPasswordBytes = 8
	maxPasswordBytes = 72
	maxEmailLength   = 254
)

var (
	ErrInvalidEmail       = errors.New("format email tidak valid")
	ErrInvalidPassword    = errors.New("password harus 8-72 byte")
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrUserNotFound       = errors.New("user tidak ditemukan")
	ErrInvalidToken       = errors.New("token tidak valid")
)

// NormalizeEmail melakukan trim, lowercase, dan validasi format dasar email.
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > maxEmailLength {
		return "", ErrInvalidEmail
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// ValidatePassword memeriksa batas panjang password sesuai batas bcrypt.
func ValidatePassword(password string) error {
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return ErrInvalidPassword
	}
	return nil
}
