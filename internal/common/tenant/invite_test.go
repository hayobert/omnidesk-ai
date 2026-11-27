package tenant

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseInviteToken(t *testing.T) {
	tenantID := uuid.New()
	longToken := strings.Repeat("a", 40)

	cases := []struct {
		name       string
		token      string
		wantTenant uuid.UUID
		wantToken  string
		wantErr    bool
	}{
		{name: "valid", token: tenantID.String() + "." + longToken, wantTenant: tenantID, wantToken: tenantID.String() + "." + longToken},
		{name: "no separator", token: tenantID.String() + longToken, wantErr: true},
		{name: "short token", token: tenantID.String() + ".short", wantErr: true},
		{name: "invalid tenant", token: "not-a-uuid." + longToken, wantErr: true},
		{name: "empty", token: "", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotTenant, gotToken, err := ParseInviteToken(tc.token)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.token)
				}
				if gotTenant != uuid.Nil {
					t.Fatalf("expected nil tenant on error, got %s", gotTenant)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotTenant != tc.wantTenant || gotToken != tc.wantToken {
				t.Fatalf("got %s/%q, want %s/%q", gotTenant, gotToken, tc.wantTenant, tc.wantToken)
			}
		})
	}
}
