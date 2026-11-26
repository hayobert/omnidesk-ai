package tenant

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestScopeContextRoundTrip(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	ctx := WithScope(context.Background(), Scope{
		TenantID: tenantID,
		UserID:   userID,
		HasUser:  true,
	})

	scope, ok := FromContext(ctx)
	if !ok {
		t.Fatal("expected scope in context")
	}
	if scope.TenantID != tenantID || scope.UserID != userID || !scope.HasUser {
		t.Fatalf("unexpected scope: %+v", scope)
	}
	if got := IDFrom(ctx); got != tenantID {
		t.Fatalf("IDFrom = %s, want %s", got, tenantID)
	}
	if got := UserIDFrom(ctx); got != userID {
		t.Fatalf("UserIDFrom = %s, want %s", got, userID)
	}
	if got := DBFrom(ctx); got != nil {
		t.Fatalf("DBFrom = %v, want nil", got)
	}
}

func TestScopeMissingFromPlainContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := FromContext(ctx); ok {
		t.Fatal("unexpected scope in plain context")
	}
	if got := IDFrom(ctx); got != uuid.Nil {
		t.Fatalf("IDFrom = %s, want uuid.Nil", got)
	}
}
