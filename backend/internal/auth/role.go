package auth

import "errors"

// Role adalah peran pengguna yang menentukan hak akses RBAC.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

// ErrInvalidRole menandai nilai role di luar whitelist RBAC.
var ErrInvalidRole = errors.New("role harus admin, operator, atau viewer")

// ErrLastAdmin mencegah admin terakhir diturunkan sehingga tidak ada admin tersisa.
var ErrLastAdmin = errors.New("admin terakhir tidak dapat diturunkan")

// ParseRole memvalidasi role terhadap whitelist tetap.
func ParseRole(raw string) (Role, error) {
	switch Role(raw) {
	case RoleAdmin, RoleOperator, RoleViewer:
		return Role(raw), nil
	default:
		return "", ErrInvalidRole
	}
}
