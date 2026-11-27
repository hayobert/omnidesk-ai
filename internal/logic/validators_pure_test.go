package logic

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func pureStringPtr(s string) *string { return &s }

func purePermSet(codes ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		out[code] = struct{}{}
	}
	return out
}

type pureSQLStateError struct{ state string }

func (e pureSQLStateError) Error() string    { return "database error: " + e.state }
func (e pureSQLStateError) SQLState() string { return e.state }

func TestValidateConversationStatus(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"open", "open", true},
		{"pending", "pending", true},
		{"resolved", "resolved", true},
		{"closed", "closed", true},
		{"empty", "", false},
		{"ticket-only status", "in_progress", false},
		{"uppercase", "OPEN", false},
		{"surrounding space", " open ", false},
		{"unknown", "archived", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := validateStatus(tc.in); got != tc.want {
				t.Fatalf("validateStatus(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateTicketStatus(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"open", "open", true},
		{"pending", "pending", true},
		{"in_progress", "in_progress", true},
		{"resolved", "resolved", true},
		{"closed", "closed", true},
		{"empty", "", false},
		{"conversation-only status", "archived", false},
		{"uppercase", "IN_PROGRESS", false},
		{"surrounding space", " open ", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := validStatus(tc.in); got != tc.want {
				t.Fatalf("validStatus(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateTicketPriority(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"low", "low", true},
		{"normal", "normal", true},
		{"high", "high", true},
		{"urgent", "urgent", true},
		{"empty", "", false},
		{"unknown", "critical", false},
		{"uppercase", "HIGH", false},
		{"surrounding space", " high ", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := validPriority(tc.in); got != tc.want {
				t.Fatalf("validPriority(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseOptionalID(t *testing.T) {
	const id = "11111111-2222-3333-4444-555555555555"
	tests := []struct {
		name    string
		raw     *string
		wantNil bool
		wantID  string
		wantErr bool
	}{
		{"nil means not provided", nil, true, "", false},
		{"empty means not provided", pureStringPtr(""), true, "", false},
		{"whitespace means not provided", pureStringPtr(" \t "), true, "", false},
		{"valid UUID", pureStringPtr(id), false, id, false},
		{"invalid UUID", pureStringPtr("not-a-uuid"), true, "", true},
		{"single surrounding spaces are accepted by uuid.Parse", pureStringPtr(" " + id + " "), false, id, false},
		{"extra surrounding whitespace is rejected", pureStringPtr("  " + id + "  "), true, "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseOptionalID(tc.raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("parseOptionalID(%v) error = %v, wantErr %v", tc.raw, err, tc.wantErr)
			}
			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil ID, got %v", *got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected a parsed ID")
			}
			if want := uuid.MustParse(tc.wantID); *got != want {
				t.Fatalf("ID = %s, want %s", *got, want)
			}
		})
	}
}

func TestNormalizeRoleCode(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"lowercase with underscore", "support_agent", "support_agent", false},
		{"hyphenated input is rejected", "  Sales-Team  ", "", true},
		{"uppercase input is lowercased", "  Admin2  ", "admin2", false},
		{"two characters is minimum", "a_", "a_", false},
		{"64 characters is maximum", "a" + strings.Repeat("b", 63), "a" + strings.Repeat("b", 63), false},
		{"one character is too short", "a", "", true},
		{"65 characters is too long", "a" + strings.Repeat("b", 64), "", true},
		{"must start with a letter", "1admin", "", true},
		{"hyphen is not allowed", "team-lead", "", true},
		{"empty", "   ", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeRoleCode(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizeRoleCode(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("normalizeRoleCode(%q) = %q, want %q", tc.in, got, tc.want)
			}
			if tc.wantErr && err.Error() != "role code must start with a lowercase letter and contain 2-64 lowercase letters, digits or underscores" {
				t.Fatalf("unexpected validation message: %q", err.Error())
			}
		})
	}
}

func TestNormalizePermissionCodes(t *testing.T) {
	tooMany := make([]string, 201)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("perm-%03d", i)
	}
	tests := []struct {
		name    string
		in      []string
		want    []string
		wantErr string
	}{
		{"nil input", nil, []string{}, ""},
		{"trim and deduplicate in input order", []string{" ticket.read ", "ticket.read", "ticket.write ", "ticket.write"}, []string{"ticket.read", "ticket.write"}, ""},
		{"case-sensitive deduplication", []string{"Read", "read", "READ"}, []string{"Read", "read", "READ"}, ""},
		{"128 bytes is allowed", []string{strings.Repeat("p", 128)}, []string{strings.Repeat("p", 128)}, ""},
		{"empty code", []string{"ticket.read", "   "}, nil, "permission codes cannot be empty"},
		{"129 bytes is rejected", []string{strings.Repeat("p", 129)}, nil, "permission code is too long"},
		{"more than 200 codes", tooMany, nil, "at most 200 permission codes may be assigned"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizePermissionCodes(tc.in)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				if got != nil {
					t.Fatalf("expected nil result on error, got %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestNormalizeRoleIDs(t *testing.T) {
	id1 := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	id2 := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	tooMany := make([]string, 21)
	for i := range tooMany {
		tooMany[i] = uuid.NewString()
	}
	tests := []struct {
		name    string
		in      []string
		want    []uuid.UUID
		wantErr string
	}{
		{"nil input", nil, []uuid.UUID{}, ""},
		{"trim and deduplicate by UUID", []string{" " + id1.String() + " ", id1.String(), id2.String()}, []uuid.UUID{id1, id2}, ""},
		{"hex case does not create a duplicate", []string{strings.ToUpper(id1.String()), id1.String()}, []uuid.UUID{id1}, ""},
		{"invalid UUID", []string{id1.String(), "nope"}, nil, "role_ids contains an invalid UUID"},
		{"empty entry", []string{""}, nil, "role_ids contains an invalid UUID"},
		{"more than 20 roles", tooMany, nil, "a member can have at most 20 roles"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeRoleIDs(tc.in)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				if got != nil {
					t.Fatalf("expected nil result on error, got %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestCanDelegatePermissions(t *testing.T) {
	tests := []struct {
		name   string
		actor  map[string]struct{}
		target map[string]struct{}
		want   bool
	}{
		{"both nil", nil, nil, true},
		{"actor missing target permission", purePermSet(), purePermSet("ticket.read"), false},
		{"empty target is always delegable", purePermSet("ticket.read"), nil, true},
		{"exact match", purePermSet("ticket.read", "ticket.write"), purePermSet("ticket.read", "ticket.write"), true},
		{"actor has extra permissions", purePermSet("ticket.read", "ticket.write"), purePermSet("ticket.read"), true},
		{"target has an extra permission", purePermSet("ticket.read"), purePermSet("ticket.read", "ticket.delete"), false},
		{"disjoint sets", purePermSet("ticket.read"), purePermSet("bill.read"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := canDelegatePermissions(tc.actor, tc.target); got != tc.want {
				t.Fatalf("canDelegatePermissions() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsUniqueViolation(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"duplicate key text", errors.New("duplicate key value violates unique constraint"), true},
		{"case insensitive text", errors.New("DUPLICATE KEY value"), true},
		{"unrelated text", errors.New("permission denied"), false},
		{"SQLSTATE 23505", pureSQLStateError{state: "23505"}, true},
		{"wrapped SQLSTATE 23505", fmt.Errorf("insert failed: %w", pureSQLStateError{state: "23505"}), true},
		{"other SQLSTATE", pureSQLStateError{state: "23503"}, false},
		{"wrapped other SQLSTATE with duplicate text", fmt.Errorf("duplicate key: %w", pureSQLStateError{state: "23503"}), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isUniqueViolation(tc.err); got != tc.want {
				t.Fatalf("isUniqueViolation(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
