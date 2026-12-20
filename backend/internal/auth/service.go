package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// User adalah data user yang aman dikembalikan ke client.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// LoginResult adalah hasil login yang berhasil.
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      User
}

// Service menangani operasi autentikasi terhadap database.
type Service struct {
	pool   *pgxpool.Pool
	tokens *tokenManager
}

// NewService membuat auth service dengan validasi konfigurasi token.
func NewService(pool *pgxpool.Pool, jwtSecret string, tokenTTL time.Duration) (*Service, error) {
	tokens, err := newTokenManager(jwtSecret, tokenTTL)
	if err != nil {
		return nil, err
	}
	return &Service{
		pool:   pool,
		tokens: tokens,
	}, nil
}

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return User{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	var user User
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, created_at
	`, normalizedEmail, string(passwordHash)).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("simpan user: %w", err)
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return LoginResult{}, err
	}
	if password == "" {
		return LoginResult{}, ErrInvalidCredentials
	}

	var (
		user         User
		passwordHash string
	)
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`, normalizedEmail).Scan(&user.ID, &user.Email, &passwordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, fmt.Errorf("cari user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, expiresAt, err := s.tokens.Issue(user.ID)
	if err != nil {
		return LoginResult{}, fmt.Errorf("terbitkan token: %w", err)
	}

	return LoginResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (User, error) {
	var user User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, created_at
		FROM users
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("ambil user: %w", err)
	}
	return user, nil
}

func (s *Service) ParseToken(token string) (int64, error) {
	return s.tokens.Parse(token)
}
