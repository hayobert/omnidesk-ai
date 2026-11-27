package logic

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func pureAssertAppError(t *testing.T, err error, code string, status int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %s", code)
	}
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *errors.AppError, got %T: %v", err, err)
	}
	if appErr.Code != code || appErr.Status != status {
		t.Fatalf("error code/status = %s/%d, want %s/%d", appErr.Code, appErr.Status, code, status)
	}
}

func TestValidateTeamNameTable(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"trimmed normal name", "  Support Team  ", false},
		{"single character", "A", false},
		{"exactly 120 ASCII bytes", strings.Repeat("a", 120), false},
		{"exactly 120 bytes of multibyte characters", strings.Repeat("团", 40), false},
		{"121 ASCII bytes", strings.Repeat("a", 121), true},
		{"123 bytes of multibyte characters", strings.Repeat("团", 41), true},
		{"empty", "", true},
		{"whitespace only", " \t ", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTeamName(tc.in)
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("validateTeamName(%q) = %v, want nil", tc.in, err)
				}
				return
			}
			pureAssertAppError(t, err, apperrors.CodeInvalidName, 400)
		})
	}
}

func TestNormalizeQuickReplyTable(t *testing.T) {
	tests := []struct {
		name string
		in   contract.SupportOpsQuickReplyInput
		want contract.SupportOpsQuickReplyInput
	}{
		{
			name: "explicit fields are trimmed and preserved",
			in:   contract.SupportOpsQuickReplyInput{Shortcut: " /greet ", Title: "  Greeting  ", Content: "  Hello there  ", Visibility: "private"},
			want: contract.SupportOpsQuickReplyInput{Shortcut: "/greet", Title: "Greeting", Content: "Hello there", Visibility: "private"},
		},
		{
			name: "shortcut and visibility default from title",
			in:   contract.SupportOpsQuickReplyInput{Shortcut: "  ", Title: "  Refund Policy  ", Content: " See docs "},
			want: contract.SupportOpsQuickReplyInput{Shortcut: "/refund-policy", Title: "Refund Policy", Content: "See docs", Visibility: "team"},
		},
		{
			name: "each space in title becomes a hyphen",
			in:   contract.SupportOpsQuickReplyInput{Title: "A  B", Content: "body"},
			want: contract.SupportOpsQuickReplyInput{Shortcut: "/a--b", Title: "A  B", Content: "body", Visibility: "team"},
		},
		{
			name: "empty title yields root shortcut",
			in:   contract.SupportOpsQuickReplyInput{Title: "  ", Content: "body", Visibility: "private"},
			want: contract.SupportOpsQuickReplyInput{Shortcut: "/", Title: "", Content: "body", Visibility: "private"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeQuickReply(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("normalizeQuickReply() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestValidateSLATable(t *testing.T) {
	tests := []struct {
		name    string
		in      contract.SupportOpsSLAInput
		wantErr bool
	}{
		{
			name: "typical enabled policy",
			in:   contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 3600, ResolutionSeconds: 86400, Enabled: true},
		},
		{
			name: "lower bounds and trimmed name",
			in:   contract.SupportOpsSLAInput{Name: "  Fast  ", FirstResponseSeconds: 60, ResolutionSeconds: 300, Enabled: true, IsDefault: true},
		},
		{
			name: "upper bounds",
			in:   contract.SupportOpsSLAInput{Name: "Slow", FirstResponseSeconds: 2592000, ResolutionSeconds: 7776000},
		},
		{
			name: "disabled non-default policy",
			in:   contract.SupportOpsSLAInput{Name: "Paused", FirstResponseSeconds: 60, ResolutionSeconds: 300},
		},
		{
			name:    "blank name",
			in:      contract.SupportOpsSLAInput{Name: "  ", FirstResponseSeconds: 60, ResolutionSeconds: 300},
			wantErr: true,
		},
		{
			name:    "first response below 60",
			in:      contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 59, ResolutionSeconds: 300},
			wantErr: true,
		},
		{
			name:    "first response above 2592000",
			in:      contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 2592001, ResolutionSeconds: 300},
			wantErr: true,
		},
		{
			name:    "resolution below 300",
			in:      contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 60, ResolutionSeconds: 299},
			wantErr: true,
		},
		{
			name:    "resolution above 7776000",
			in:      contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 60, ResolutionSeconds: 7776001},
			wantErr: true,
		},
		{
			name:    "default must be enabled",
			in:      contract.SupportOpsSLAInput{Name: "Gold", FirstResponseSeconds: 60, ResolutionSeconds: 300, IsDefault: true, Enabled: false},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSLA(tc.in)
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("validateSLA(%+v) = %v, want nil", tc.in, err)
				}
				return
			}
			pureAssertAppError(t, err, apperrors.CodeInvalidSla, 400)
		})
	}
}
