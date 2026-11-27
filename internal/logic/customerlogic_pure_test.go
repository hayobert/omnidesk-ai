package logic

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func pureAssertStringPtr(t *testing.T, got *string, want *string) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Fatalf("expected nil, got %q", *got)
		}
		return
	}
	if got == nil {
		t.Fatalf("expected %q, got nil", *want)
	}
	if *got != *want {
		t.Fatalf("got %q, want %q", *got, *want)
	}
}

func TestNormalizeNullableTable(t *testing.T) {
	tests := []struct {
		name    string
		in      *string
		max     int
		field   string
		want    *string
		wantErr bool
	}{
		{"nil stays nil", nil, 10, "display_name", nil, false},
		{"blank stays nil", pureStringPtr(" \t "), 10, "display_name", nil, false},
		{"value is trimmed", pureStringPtr("  Alice  "), 10, "display_name", pureStringPtr("Alice"), false},
		{"exactly max runes", pureStringPtr(strings.Repeat("中", 5)), 5, "display_name", pureStringPtr(strings.Repeat("中", 5)), false},
		{"more than max runes", pureStringPtr(strings.Repeat("中", 6)), 5, "display_name", nil, true},
		{"invalid UTF-8", pureStringPtr(string([]byte{'a', 0xff})), 10, "display_name", nil, true},
		{"max zero rejects a value", pureStringPtr("a"), 0, "display_name", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeNullable(tc.in, tc.max, tc.field)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizeNullable() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, contract.CustomerErrInvalidInput) {
					t.Fatalf("expected CustomerErrInvalidInput, got %v", err)
				}
				if !strings.Contains(err.Error(), tc.field) {
					t.Fatalf("error should identify field %q: %v", tc.field, err)
				}
				return
			}
			pureAssertStringPtr(t, got, tc.want)
		})
	}
}

func TestCustomerNormalizeEmailTable(t *testing.T) {
	tooLong := strings.Repeat("a", 255)
	tests := []struct {
		name    string
		in      *string
		want    *string
		wantErr bool
	}{
		{"nil stays nil", nil, nil, false},
		{"blank stays nil", pureStringPtr("  "), nil, false},
		{"trim and lowercase", pureStringPtr("  ADMIN@Example.COM "), pureStringPtr("admin@example.com"), false},
		{"plus address", pureStringPtr("Alice+Work@Example.com"), pureStringPtr("alice+work@example.com"), false},
		{"display name is rejected", pureStringPtr("Bob <bob@example.com>"), nil, true},
		{"missing domain", pureStringPtr("not-an-email"), nil, true},
		{"too long", pureStringPtr(tooLong), nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := customerNormalizeEmail(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("customerNormalizeEmail(%v) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, contract.CustomerErrInvalidInput) {
					t.Fatalf("expected CustomerErrInvalidInput, got %v", err)
				}
				return
			}
			pureAssertStringPtr(t, got, tc.want)
		})
	}
}

func TestNormalizePhoneTable(t *testing.T) {
	tests := []struct {
		name    string
		in      *string
		want    *string
		wantErr bool
	}{
		{"nil stays nil", nil, nil, false},
		{"blank stays nil", pureStringPtr("  "), nil, false},
		{"punctuation is kept in display form", pureStringPtr(" +86 (138) 0000-0000 "), pureStringPtr("+86 (138) 0000-0000"), false},
		{"plain digits", pureStringPtr("13800000000"), pureStringPtr("13800000000"), false},
		{"20 digits is allowed", pureStringPtr(strings.Repeat("1", 20)), pureStringPtr(strings.Repeat("1", 20)), false},
		{"letters are rejected", pureStringPtr("abc-123"), nil, true},
		{"too few digits", pureStringPtr("1234"), nil, true},
		{"21 digits is rejected", pureStringPtr(strings.Repeat("1", 21)), nil, true},
		{"more than 32 runes", pureStringPtr(strings.Repeat("1", 33)), nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizePhone(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizePhone(%v) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, contract.CustomerErrInvalidInput) {
					t.Fatalf("expected CustomerErrInvalidInput, got %v", err)
				}
				return
			}
			pureAssertStringPtr(t, got, tc.want)
		})
	}
}

func TestNormalizeMetadataTable(t *testing.T) {
	atLimit, err := json.Marshal(map[string]string{"a": strings.Repeat("x", 16376)})
	if err != nil {
		t.Fatal(err)
	}
	overLimit, err := json.Marshal(map[string]string{"a": strings.Repeat("x", 16377)})
	if err != nil {
		t.Fatal(err)
	}
	if len(atLimit) != 16*1024 || len(overLimit) != 16*1024+1 {
		t.Fatalf("unexpected test payload sizes: %d and %d", len(atLimit), len(overLimit))
	}
	tests := []struct {
		name    string
		in      json.RawMessage
		want    string
		wantErr bool
	}{
		{"nil raw message", nil, `{}`, false},
		{"empty raw message", json.RawMessage(""), `{}`, false},
		{"object keys are compacted and sorted", json.RawMessage(`{"b":2, "a":1}`), `{"a":1,"b":2}`, false},
		{"nested object", json.RawMessage(`{"source":{"name":"web"}}`), `{"source":{"name":"web"}}`, false},
		{"exactly 16 KB", json.RawMessage(atLimit), string(atLimit), false},
		{"more than 16 KB", json.RawMessage(overLimit), "", true},
		{"null", json.RawMessage(`null`), "", true},
		{"array", json.RawMessage(`[]`), "", true},
		{"string", json.RawMessage(`"x"`), "", true},
		{"malformed JSON", json.RawMessage(`{`), "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeMetadata(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizeMetadata(%s) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, contract.CustomerErrInvalidInput) {
					t.Fatalf("expected CustomerErrInvalidInput, got %v", err)
				}
				if got != nil {
					t.Fatalf("expected nil result on error, got %s", got)
				}
				return
			}
			if string(got) != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestUpdateFieldNamesTable(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]any
		want []string
	}{
		{"nil map", nil, []string{}},
		{"only updated_at", map[string]any{"updated_at": "now()"}, []string{}},
		{"sorted and excludes updated_at", map[string]any{"updated_at": "now()", "phone": nil, "email": nil, "display_name": nil}, []string{"display_name", "email", "phone"}},
		{"metadata only", map[string]any{"metadata": json.RawMessage(`{}`)}, []string{"metadata"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := updateFieldNames(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("updateFieldNames() = %#v, want %#v", got, tc.want)
			}
		})
	}
}
