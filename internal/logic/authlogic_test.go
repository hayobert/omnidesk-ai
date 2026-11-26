package logic

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestAuthNormalizeEmail(t *testing.T) {
	got, err := authNormalizeEmail("  Admin@Example.COM  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "admin@example.com" {
		t.Fatalf("got %q, want normalized email", got)
	}

	if _, err := authNormalizeEmail("not-an-email"); !errors.Is(err, errInvalidInput) {
		t.Fatalf("expected errInvalidInput, got %v", err)
	}
}

func TestValidatePasswordPolicy(t *testing.T) {
	if err := validatePassword("short"); !errors.Is(err, errInvalidInput) {
		t.Fatalf("expected short password to be rejected, got %v", err)
	}
	if err := validatePassword("Correct-Horse-Battery-42"); err != nil {
		t.Fatalf("expected valid password, got %v", err)
	}
}

func TestRefreshTokenTenantAndHash(t *testing.T) {
	tenantID := uuid.New()
	token := tenantID.String() + ".some-random-secret"

	parsed, err := parseRefreshTenant(token)
	if err != nil {
		t.Fatal(err)
	}
	if parsed != tenantID {
		t.Fatalf("tenant mismatch: got %s want %s", parsed, tenantID)
	}
	if hashRefreshToken(token) == hashRefreshToken(token+"x") {
		t.Fatal("different tokens must have different hashes")
	}
}
