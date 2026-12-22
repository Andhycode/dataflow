package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParseRole(t *testing.T) {
	valid := []struct {
		input string
		want  Role
	}{
		{input: "admin", want: RoleAdmin},
		{input: "operator", want: RoleOperator},
		{input: "viewer", want: RoleViewer},
	}
	for _, tt := range valid {
		got, err := ParseRole(tt.input)
		if err != nil {
			t.Fatalf("ParseRole(%q) error = %v", tt.input, err)
		}
		if got != tt.want {
			t.Errorf("ParseRole(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}

	for _, input := range []string{"", "Admin", "superadmin", " operator "} {
		if _, err := ParseRole(input); !errors.Is(err, ErrInvalidRole) {
			t.Errorf("ParseRole(%q) error = %v, want ErrInvalidRole", input, err)
		}
	}
}

func TestNewServiceBootstrapAdminOption(t *testing.T) {
	if _, err := NewService(nil, strings.Repeat("a", 32), time.Hour, WithBootstrapAdminEmail("bukan-email")); err == nil {
		t.Fatal("NewService() error = nil, want error untuk BOOTSTRAP_ADMIN_EMAIL invalid")
	}

	service, err := NewService(nil, strings.Repeat("a", 32), time.Hour, WithBootstrapAdminEmail("  Admin@Example.COM "))
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	if service.bootstrapAdminEmail != "admin@example.com" {
		t.Errorf("bootstrapAdminEmail = %q, want admin@example.com", service.bootstrapAdminEmail)
	}

	empty, err := NewService(nil, strings.Repeat("a", 32), time.Hour, WithBootstrapAdminEmail("   "))
	if err != nil {
		t.Fatalf("NewService() dengan email kosong error = %v", err)
	}
	if empty.bootstrapAdminEmail != "" {
		t.Errorf("bootstrapAdminEmail = %q, want kosong", empty.bootstrapAdminEmail)
	}
}
