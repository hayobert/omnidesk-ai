package logic

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func TestSegmentWhereManualAddOverridesDynamicCriteria(t *testing.T) {
	segmentID := uuid.New()
	emailPresent := true
	criteria := contract.CRMSegmentCriteria{
		LifecycleStage: "churned",
		EmailPresent:   &emailPresent,
	}

	args := []any{}
	where := segmentWhere(criteria, segmentID, &args)

	if !strings.Contains(where, "csm_removed") || !strings.Contains(where, "csm_added") {
		t.Fatalf("expected manual add/remove clauses, got %s", where)
	}
	if !strings.Contains(where, "csm_added") || !strings.Contains(where, " OR (") {
		t.Fatalf("expected manual add OR dynamic criteria, got %s", where)
	}
	want := []any{segmentID, segmentID, "churned"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("unexpected args: got %#v, want %#v", args, want)
	}
}

func TestSegmentWhereWithoutSegmentIDUsesDynamicOnly(t *testing.T) {
	args := []any{}
	where := segmentWhere(contract.CRMSegmentCriteria{LifecycleStage: "new"}, uuid.Nil, &args)

	if strings.Contains(where, "customer_segment_members") {
		t.Fatalf("unexpected manual member clause: %s", where)
	}
	want := []any{"new"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("unexpected args: got %#v, want %#v", args, want)
	}
}
