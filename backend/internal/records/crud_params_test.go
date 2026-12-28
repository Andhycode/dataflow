package records

import (
	"errors"
	"testing"
)

func assertCRUDValidationError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want validation error")
	}
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error type = %T, want *ValidationError (%v)", err, err)
	}
	if validationErr.Message == "" {
		t.Error("pesan validation error kosong")
	}
}

func TestCreateParamsValidateValid(t *testing.T) {
	params := CreateParams{
		Code:     "REC-0000001",
		Name:     "Falcon Alpha",
		Category: "electronics",
		Status:   "active",
		Amount:   "125000.00",
	}
	if err := params.Validate(); err != nil {
		t.Fatalf("CreateParams.Validate() error = %v", err)
	}
}

func TestCreateParamsValidateInvalid(t *testing.T) {
	tests := []struct {
		name    string
		params  CreateParams
		wantMsg string
	}{
		{name: "code kosong", params: CreateParams{Code: "", Name: "X", Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "code wajib diisi"},
		{name: "code hanya spasi", params: CreateParams{Code: "   ", Name: "X", Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "code wajib diisi"},
		{name: "code terlalu panjang", params: CreateParams{Code: string(make([]byte, 33)), Name: "X", Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "code maksimal 32 karakter"},
		{name: "name kosong", params: CreateParams{Code: "REC-1", Name: "", Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "name wajib diisi"},
		{name: "name hanya spasi", params: CreateParams{Code: "REC-1", Name: "   ", Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "name wajib diisi"},
		{name: "name terlalu panjang", params: CreateParams{Code: "REC-1", Name: string(make([]byte, 161)), Category: "electronics", Status: "active", Amount: "10.00"}, wantMsg: "name maksimal 160 karakter"},
		{name: "category tidak valid", params: CreateParams{Code: "REC-1", Name: "X", Category: "unknown", Status: "active", Amount: "10.00"}, wantMsg: "category tidak valid"},
		{name: "status tidak valid", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "deleted", Amount: "10.00"}, wantMsg: "status tidak valid"},
		{name: "amount kosong", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: ""}, wantMsg: "amount wajib diisi"},
		{name: "amount negatif", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: "-1.00"}, wantMsg: "amount harus desimal non-negatif maksimal 2 angka di belakang koma"},
		{name: "amount 3 desimal", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: "10.001"}, wantMsg: "amount harus desimal non-negatif maksimal 2 angka di belakang koma"},
		{name: "amount tanpa digit depan", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: ".50"}, wantMsg: "amount harus desimal non-negatif maksimal 2 angka di belakang koma"},
		{name: "amount terlalu besar", params: CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: "9999999999999.99"}, wantMsg: "amount melebihi batas NUMERIC(14,2)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			assertCRUDValidationError(t, err)
		})
	}
}

func TestCreateParamsValidateAmountValid(t *testing.T) {
	for _, amount := range []string{"0", "0.0", "0.00", "1", "1.5", "1.50", "100", "999999999999.99"} {
		params := CreateParams{Code: "REC-1", Name: "X", Category: "electronics", Status: "active", Amount: amount}
		if err := params.Validate(); err != nil {
			t.Errorf("amount %q valid tapi ditolak: %v", amount, err)
		}
	}
}

func TestUpdateParamsValidateValid(t *testing.T) {
	tests := []struct {
		name string
		p    UpdateParams
	}{
		{name: "hanya code", p: UpdateParams{Code: strPtr("REC-0000002")}},
		{name: "hanya name", p: UpdateParams{Name: strPtr("Falcon Beta")}},
		{name: "hanya category", p: UpdateParams{Category: strPtr("fashion")}},
		{name: "hanya status", p: UpdateParams{Status: strPtr("inactive")}},
		{name: "hanya amount", p: UpdateParams{Amount: strPtr("200.00")}},
		{name: "semua field", p: UpdateParams{Code: strPtr("REC-3"), Name: strPtr("Z"), Category: strPtr("books"), Status: strPtr("pending"), Amount: strPtr("50.00")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.p.Validate(); err != nil {
				t.Errorf("UpdateParams.Validate() error = %v", err)
			}
		})
	}
}

func TestUpdateParamsValidateInvalid(t *testing.T) {
	tests := []struct {
		name   string
		params UpdateParams
	}{
		{name: "tidak ada field", params: UpdateParams{}},
		{name: "code kosong", params: UpdateParams{Code: strPtr("")}},
		{name: "code spasi", params: UpdateParams{Code: strPtr("   ")}},
		{name: "category invalid", params: UpdateParams{Category: strPtr("unknown")}},
		{name: "status invalid", params: UpdateParams{Status: strPtr("deleted")}},
		{name: "amount invalid", params: UpdateParams{Amount: strPtr("abc")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			assertCRUDValidationError(t, err)
		})
	}
}

func strPtr(s string) *string {
	return &s
}
