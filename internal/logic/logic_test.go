package logic

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func strptr(s string) *string { return &s }

func TestCustomerNormalizeEmail(t *testing.T) {
	got, err := customerNormalizeEmail(strptr("  ADMIN@Example.COM "))
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || *got != "admin@example.com" {
		t.Fatalf("unexpected normalized email: %#v", got)
	}
}

func TestNormalizeEmailRejectsInvalid(t *testing.T) {
	for _, value := range []string{"not-an-email", "a@example.com display"} {
		if _, err := customerNormalizeEmail(strptr(value)); err == nil {
			t.Fatalf("expected invalid email %q", value)
		}
	}
}

func TestNormalizeMetadataRequiresObject(t *testing.T) {
	for _, raw := range []json.RawMessage{json.RawMessage(`null`), json.RawMessage(`[]`), json.RawMessage(`"x"`), json.RawMessage(`{`)} {
		if _, err := normalizeMetadata(raw); err == nil {
			t.Fatalf("expected metadata rejection: %s", raw)
		}
	}
	got, err := normalizeMetadata(json.RawMessage(`{"source":"web"}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"source":"web"}` {
		t.Fatalf("unexpected metadata: %s", got)
	}
}

func TestNormalizeNullableEmptyClears(t *testing.T) {
	got, err := normalizeNullable(strptr("  "), 128, "display_name")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected empty value to normalize to nil")
	}
}

func TestNormalizeContactValues(t *testing.T) {
	display, normalized, err := normalizeContactValue("email", "  Agent@Example.COM ")
	if err != nil || display != "Agent@Example.COM" || normalized != "agent@example.com" {
		t.Fatalf("unexpected email contact: %q %q %v", display, normalized, err)
	}
	display, normalized, err = normalizeContactValue("phone", " +86 (138) 0000-0000 ")
	if err != nil || display != "+86 (138) 0000-0000" || normalized != "+8613800000000" {
		t.Fatalf("unexpected phone contact: %q %q %v", display, normalized, err)
	}
	display, normalized, err = normalizeContactValue("other", "  @Alice  ")
	if err != nil || display != "@Alice" || normalized != "@alice" {
		t.Fatalf("unexpected other contact: %q %q %v", display, normalized, err)
	}
	for _, tc := range []struct{ kind, value string }{
		{"email", "not-an-email"}, {"phone", "abc-123"}, {"phone", "123"},
		{"fax", "123456"}, {"email", ""},
	} {
		if _, _, err := normalizeContactValue(tc.kind, tc.value); !errors.Is(err, contract.CustomerErrInvalidContact) {
			t.Fatalf("expected ErrInvalidContact for %s %q, got %v", tc.kind, tc.value, err)
		}
	}
}

func TestBuildContactUpdateNormalizesValue(t *testing.T) {
	value := " Alice+Work@Example.com "
	updates, err := NewCustomerLogic(context.Background()).BuildContactUpdate("email", contract.CustomerUpdateContactInput{Value: &value})
	if err != nil {
		t.Fatal(err)
	}
	if updates["normalized_value"] != "alice+work@example.com" {
		t.Fatalf("unexpected normalized value: %#v", updates["normalized_value"])
	}
}

func TestNormalizeExternalIDAndBuildIdentity(t *testing.T) {
	got, err := NormalizeExternalID("  Web_User-AbC-123  ")
	if err != nil || got != "Web_User-AbC-123" {
		t.Fatalf("unexpected external ID: %q %v", got, err)
	}
	for _, value := range []string{"  ", strings.Repeat("x", maxExternalIdentityLength+1), "user\n123"} {
		if _, err := NormalizeExternalID(value); err == nil {
			t.Fatalf("expected rejection of %q", value)
		}
	}
	tenantID, customerID, channelID := uuid.New(), uuid.New(), uuid.New()
	item, err := NewCustomerLogic(context.Background()).BuildIdentity(tenantID, customerID, contract.CustomerAttachIdentityInput{
		ChannelID: channelID, ExternalID: " external-100 ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.TenantID != tenantID || item.CustomerID != customerID || item.ChannelID != channelID || item.ExternalID != "external-100" {
		t.Fatalf("unexpected identity: %#v", item)
	}
	if _, err := NewCustomerLogic(context.Background()).BuildIdentity(tenantID, customerID, contract.CustomerAttachIdentityInput{ExternalID: "external-100"}); err == nil {
		t.Fatal("expected missing channel ID to fail")
	}
}

func TestNormalizeNoteAndBuild(t *testing.T) {
	got, err := normalizeCustomerNote("  first line\nsecond line  ")
	if err != nil || got != "first line\nsecond line" {
		t.Fatalf("unexpected note: %q %v", got, err)
	}
	for _, value := range []string{" \n\t ", strings.Repeat("中", maxCustomerNoteLength+1)} {
		if _, err := normalizeCustomerNote(value); err == nil {
			t.Fatal("expected note rejection")
		}
	}
	tenantID, customerID, authorID := uuid.New(), uuid.New(), uuid.New()
	item, err := NewCustomerLogic(context.Background()).BuildNoteCreate(tenantID, customerID, authorID, contract.CustomerNoteInput{Content: "call customer"})
	if err != nil || item.TenantID != tenantID || item.CustomerID != customerID || item.AuthorID != authorID {
		t.Fatalf("unexpected note: %#v %v", item, err)
	}
}

func TestTagNormalization(t *testing.T) {
	if got, err := normalizeTagName("  VIP客户  "); err != nil || got != "VIP客户" {
		t.Fatalf("unexpected tag name: %q %v", got, err)
	}
	if _, err := normalizeTagName("  "); !errors.Is(err, contract.CustomerErrInvalidTag) {
		t.Fatalf("expected ErrInvalidTag, got %v", err)
	}
	for _, value := range []string{"#abc", "#AABBCC"} {
		got, err := normalizeTagColor(&value)
		if err != nil || got == nil || *got != value {
			t.Fatalf("expected %q to be accepted, got %#v %v", value, got, err)
		}
	}
	for _, value := range []string{"red", "#12", "#GGGGGG", "AABBCC", "#AABBCCDD"} {
		if _, err := normalizeTagColor(&value); !errors.Is(err, contract.CustomerErrInvalidTag) {
			t.Fatalf("expected invalid color %q, got %v", value, err)
		}
	}
	empty := "  "
	if got, err := normalizeTagDescription(&empty); err != nil || got != nil {
		t.Fatalf("expected blank description to normalize to nil, got %#v %v", got, err)
	}
	id1, id2 := uuid.New(), uuid.New()
	got, err := uniqueTagIDs([]uuid.UUID{id1, id1, id2})
	if err != nil || len(got) != 2 || got[0] != id1 || got[1] != id2 {
		t.Fatalf("unexpected deduplicated IDs: %#v %v", got, err)
	}
	if _, err := uniqueTagIDs(nil); !errors.Is(err, contract.CustomerErrInvalidTag) {
		t.Fatalf("expected empty list rejection, got %v", err)
	}
	color, description := " #F59E0B ", "  Important customers  "
	tag, err := NewCustomerLogic(context.Background()).BuildTag(contract.CustomerTagInput{Name: " VIP客户 ", Color: &color, Description: &description})
	if err != nil || tag.Name != "VIP客户" || tag.Color == nil || *tag.Color != "#F59E0B" || tag.Description == nil || *tag.Description != "Important customers" {
		t.Fatalf("unexpected tag: %#v %v", tag, err)
	}
}

func TestParseCustomerSearchFilters(t *testing.T) {
	f, err := parseCustomerSearchFilters(url.Values{})
	if err != nil || f.Page != 1 || f.PageSize != 20 || f.SortBy != "created_at" || f.Order != "desc" || f.TagMatch != "any" {
		t.Fatalf("unexpected defaults: %+v %v", f, err)
	}
	channelID, tagID := uuid.New(), uuid.New()
	f, err = parseCustomerSearchFilters(url.Values{
		"keyword": {" Alice "}, "email": {"example.com"}, "phone": {"+81 (90) 1234-5678"},
		"channel_id": {channelID.String()}, "tag_ids": {tagID.String()}, "tag_match": {"all"},
		"has_email": {"true"}, "created_from": {"2026-01-01T00:00:00Z"},
		"created_to": {"2026-12-31T23:59:59Z"}, "sort_by": {"updated_at"}, "order": {"asc"},
		"page": {"2"}, "page_size": {"50"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if f.ChannelID == nil || *f.ChannelID != channelID || len(f.TagIDs) != 1 || f.TagIDs[0] != tagID || f.TagMatch != "all" {
		t.Fatalf("filters not parsed: %+v", f)
	}
	if f.HasEmail == nil || !*f.HasEmail || f.Page != 2 || f.PageSize != 50 || f.SortBy != "updated_at" || f.Order != "asc" {
		t.Fatalf("filters not parsed: %+v", f)
	}
	ids := make([]string, 21)
	for i := range ids {
		ids[i] = uuid.NewString()
	}
	for _, values := range []url.Values{
		{"tag_ids": {"not-a-uuid"}},
		{"created_from": {"2026-12-01T00:00:00Z"}, "created_to": {"2026-01-01T00:00:00Z"}},
		{"tag_ids": {strings.Join(ids, ",")}},
	} {
		if _, err := parseCustomerSearchFilters(values); err == nil {
			t.Fatalf("expected rejection of %v", values)
		}
	}
	got, err := parseOptionalTime("2026-01-01T09:00:00+09:00")
	want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err != nil || got == nil || !got.Equal(want) {
		t.Fatalf("expected %s, got %v %v", want, got, err)
	}
}
