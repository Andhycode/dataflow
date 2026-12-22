package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const rbacAdvisoryLockKey int64 = 0x72626163 // "rbac"

// User adalah data user yang aman dikembalikan ke client.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// LoginResult adalah hasil login yang berhasil.
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      User
}

// UserListResult adalah satu halaman user untuk admin.
type UserListResult struct {
	Users   []User
	HasMore bool
}

// Service menangani operasi autentikasi terhadap database.
type Service struct {
	pool                *pgxpool.Pool
	tokens              *tokenManager
	bootstrapAdminEmail string
}

// ServiceOption mengatur perilaku opsional auth service.
type ServiceOption func(*Service) error

// WithBootstrapAdminEmail menentukan satu-satunya email akun terdaftar yang
// boleh dipromosikan menjadi admin pertama lewat EnsureBootstrapAdmin. Email
// dinormalisasi dan divalidasi seperti email registrasi. Opsi ini tidak pernah
// memengaruhi role saat registrasi dan tidak membuat akun.
func WithBootstrapAdminEmail(rawEmail string) ServiceOption {
	return func(s *Service) error {
		if strings.TrimSpace(rawEmail) == "" {
			s.bootstrapAdminEmail = ""
			return nil
		}
		email, err := NormalizeEmail(rawEmail)
		if err != nil {
			return fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL tidak valid: %w", err)
		}
		s.bootstrapAdminEmail = email
		return nil
	}
}

// NewService membuat auth service dengan validasi konfigurasi token.
func NewService(pool *pgxpool.Pool, jwtSecret string, tokenTTL time.Duration, opts ...ServiceOption) (*Service, error) {
	tokens, err := newTokenManager(jwtSecret, tokenTTL)
	if err != nil {
		return nil, err
	}
	service := &Service{
		pool:   pool,
		tokens: tokens,
	}
	for _, opt := range opts {
		if err := opt(service); err != nil {
			return nil, err
		}
	}
	return service, nil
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

	var (
		user     User
		roleText string
	)
	// Registrasi publik selalu menjadi viewer. Pengetahuan atas alamat email
	// bukan bukti kepemilikan email, jadi BOOTSTRAP_ADMIN_EMAIL tidak boleh
	// mempromosikan akun pada saat registrasi. Promosi hanya dilakukan oleh
	// EnsureBootstrapAdmin untuk akun yang sudah terdaftar.
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, 'viewer')
		RETURNING id, email, role, created_at
	`, normalizedEmail, string(passwordHash)).Scan(&user.ID, &user.Email, &roleText, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("simpan user: %w", err)
	}
	user.Role = Role(roleText)

	return user, nil
}

// EnsureBootstrapAdmin mempromosikan akun BOOTSTRAP_ADMIN_EMAIL yang sudah ada
// hanya bila belum ada admin sama sekali. Tidak ada pembuatan akun atau
// password default; akun tetap didaftarkan lewat alur register biasa. Bila
// email belum terdaftar, fungsi ini no-op dan mengembalikan false.
func (s *Service) EnsureBootstrapAdmin(ctx context.Context) (bool, error) {
	if s.bootstrapAdminEmail == "" {
		return false, nil
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE users
		SET role = 'admin'
		WHERE email = $1
		  AND role <> 'admin'
		  AND NOT EXISTS (SELECT 1 FROM users WHERE role = 'admin')
	`, s.bootstrapAdminEmail)
	if err != nil {
		return false, fmt.Errorf("bootstrap admin: %w", err)
	}
	return tag.RowsAffected() > 0, nil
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
		roleText     string
		passwordHash string
	)
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, role, password_hash, created_at
		FROM users
		WHERE email = $1
	`, normalizedEmail).Scan(&user.ID, &user.Email, &roleText, &passwordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, fmt.Errorf("cari user: %w", err)
	}
	user.Role = Role(roleText)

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
	var (
		user     User
		roleText string
	)
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, role, created_at
		FROM users
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Email, &roleText, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("ambil user: %w", err)
	}
	user.Role = Role(roleText)
	return user, nil
}

// ListUsers mengambil user secara keyset berdasarkan id (ascending).
func (s *Service) ListUsers(ctx context.Context, limit int, afterID int64) (UserListResult, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, role, created_at
		FROM users
		WHERE id > $1
		ORDER BY id ASC
		LIMIT $2
	`, afterID, limit+1)
	if err != nil {
		return UserListResult{}, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0, limit+1)
	for rows.Next() {
		var (
			user     User
			roleText string
		)
		if err := rows.Scan(&user.ID, &user.Email, &roleText, &user.CreatedAt); err != nil {
			return UserListResult{}, fmt.Errorf("scan user: %w", err)
		}
		user.Role = Role(roleText)
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return UserListResult{}, fmt.Errorf("iterasi users: %w", err)
	}

	hasMore := len(users) > limit
	if hasMore {
		users = users[:limit]
	}
	return UserListResult{Users: users, HasMore: hasMore}, nil
}

// UpdateUserRole mengubah role target. Admin terakhir tidak boleh diturunkan;
// pengecekan dan update dilakukan dalam transaksi dengan advisory lock agar
// dua admin tidak dapat saling menurunkan secara bersamaan.
func (s *Service) UpdateUserRole(ctx context.Context, targetID int64, role Role) (User, error) {
	if _, err := ParseRole(string(role)); err != nil {
		return User{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("mulai transaksi role: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			// Rollback setelah commit adalah no-op; error lain hanya dicatat pemanggil.
		}
	}()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, rbacAdvisoryLockKey); err != nil {
		return User{}, fmt.Errorf("lock role: %w", err)
	}

	var (
		user     User
		roleText string
	)
	err = tx.QueryRow(ctx, `
		SELECT id, email, role, created_at
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, targetID).Scan(&user.ID, &user.Email, &roleText, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("ambil user target: %w", err)
	}
	user.Role = Role(roleText)

	if user.Role == RoleAdmin && role != RoleAdmin {
		var adminCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&adminCount); err != nil {
			return User{}, fmt.Errorf("hitung admin: %w", err)
		}
		if adminCount <= 1 {
			return User{}, ErrLastAdmin
		}
	}

	if user.Role != role {
		if err := tx.QueryRow(ctx, `
			UPDATE users
			SET role = $2
			WHERE id = $1
			RETURNING role
		`, targetID, string(role)).Scan(&roleText); err != nil {
			return User{}, fmt.Errorf("update role user: %w", err)
		}
		user.Role = Role(roleText)
	}

	if err := tx.Commit(ctx); err != nil {
		return User{}, fmt.Errorf("commit role user: %w", err)
	}
	return user, nil
}

func (s *Service) ParseToken(token string) (int64, error) {
	return s.tokens.Parse(token)
}
