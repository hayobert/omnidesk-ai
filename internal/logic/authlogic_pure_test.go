package logic

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestPersonalWorkspaceSlugTable(t *testing.T) {
	tests := []struct {
		name string
		id   uuid.UUID
		want string
	}{
		{"fixed hex prefix", uuid.MustParse("12345678-90ab-cdef-1234-567890abcdef"), "personal-1234567890ab"},
		{"letters are preserved", uuid.MustParse("abcdefab-cdef-1234-5678-90abcdef1234"), "personal-abcdefabcdef"},
		{"nil UUID", uuid.Nil, "personal-000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := personalWorkspaceSlug(tc.id); got != tc.want {
				t.Fatalf("personalWorkspaceSlug(%s) = %q, want %q", tc.id, got, tc.want)
			}
		})
	}
}

func TestPersonalWorkspaceNameTable(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		want        string
	}{
		{"trim display name", "  Alice  ", "Alice的个人空间"},
		{"Chinese display name", "  张三  ", "张三的个人空间"},
		{"empty display name", "   ", "的个人空间"},
		{"exactly 128 bytes", strings.Repeat("a", 113), strings.Repeat("a", 113) + "的个人空间"},
		{"truncated to first 128 bytes", strings.Repeat("a", 130), strings.Repeat("a", 128)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := personalWorkspaceName(tc.displayName); got != tc.want {
				t.Fatalf("personalWorkspaceName(%q) = %q, want %q", tc.displayName, got, tc.want)
			}
		})
	}
}

func TestParseRefreshTenantTable(t *testing.T) {
	const tenantID = "11111111-2222-3333-4444-555555555555"
	tests := []struct {
		name    string
		raw     string
		want    uuid.UUID
		wantErr bool
	}{
		{"valid token", tenantID + ".secret", uuid.MustParse(tenantID), false},
		{"secret may contain dots", tenantID + ".a.b.c", uuid.MustParse(tenantID), false},
		{"missing separator", tenantID, uuid.Nil, true},
		{"empty secret", tenantID + ".", uuid.Nil, true},
		{"invalid tenant UUID", "not-a-uuid.secret", uuid.Nil, true},
		{"empty tenant part", ".secret", uuid.Nil, true},
		{"empty token", "", uuid.Nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRefreshTenant(tc.raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("parseRefreshTenant(%q) error = %v, wantErr %v", tc.raw, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("tenant = %s, want %s", got, tc.want)
			}
			if tc.wantErr && err.Error() != "malformed refresh token" {
				t.Fatalf("unexpected error message: %q", err.Error())
			}
		})
	}
}

func TestHashRefreshTokenTable(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"empty", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"token", "token", "3c469e9d6c5875d37a43f353d4f88e61fcf812c66eee3457465a40b0da4153e0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := hashRefreshToken(tc.raw); got != tc.want {
				t.Fatalf("hashRefreshToken(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
	if hashRefreshToken("token") == hashRefreshToken("tokenx") {
		t.Fatal("different raw tokens must have different hashes")
	}
}
