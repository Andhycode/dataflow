package auth

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid lowercase", input: "user@example.com", want: "user@example.com"},
		{name: "trim dan lowercase", input: "  User.Name+tag@Example.COM  ", want: "user.name+tag@example.com"},
		{name: "kosong", input: "   ", wantErr: true},
		{name: "tanpa at", input: "user.example.com", wantErr: true},
		{name: "display name", input: "User <user@example.com>", wantErr: true},
		{name: "terlalu panjang", input: strings.Repeat("a", 250) + "@example.com", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeEmail(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NormalizeEmail(%q) error = nil, want error", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeEmail(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "terlalu pendek", input: "1234567", wantErr: true},
		{name: "minimal 8", input: "12345678"},
		{name: "72 byte", input: strings.Repeat("a", 72)},
		{name: "lebih dari 72", input: strings.Repeat("a", 73), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.input)
			if tt.wantErr && err == nil {
				t.Fatal("ValidatePassword() error = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidatePassword() error = %v", err)
			}
		})
	}
}
