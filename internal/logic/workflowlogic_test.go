package logic

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func pureWorkflowCondition(field, operator, value string) contract.WorkflowCondition {
	return contract.WorkflowCondition{Field: field, Operator: operator, Value: json.RawMessage(value)}
}

func pureWorkflowAction(actionType, config string) contract.WorkflowAction {
	return contract.WorkflowAction{Type: actionType, Config: json.RawMessage(config)}
}

func pureValidWorkflowInput() *contract.WorkflowDefinitionInput {
	return &contract.WorkflowDefinitionInput{
		Name:        "  Rule  ",
		Description: "  Description  ",
		TriggerType: "conversation.created",
		Actions:     []contract.WorkflowAction{pureWorkflowAction("set_priority", `{"priority":3}`)},
	}
}

func TestNumberAndStringValue(t *testing.T) {
	tests := []struct {
		name      string
		in        any
		wantNum   float64
		wantNumOK bool
		wantStr   string
	}{
		{"float64", float64(1.25), 1.25, true, ""},
		{"int is not a JSON number", int(2), 0, false, ""},
		{"string is not a JSON number", "2.5", 0, false, "2.5"},
		{"bool", true, 0, false, ""},
		{"nil", nil, 0, false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotNum, ok := number(tc.in)
			if gotNum != tc.wantNum || ok != tc.wantNumOK {
				t.Fatalf("number(%v) = (%v, %v), want (%v, %v)", tc.in, gotNum, ok, tc.wantNum, tc.wantNumOK)
			}
			if got := stringValue(tc.in); got != tc.wantStr {
				t.Fatalf("stringValue(%v) = %q, want %q", tc.in, got, tc.wantStr)
			}
		})
	}
}

func TestResolveWorkflowPath(t *testing.T) {
	root := map[string]any{
		"conversation": map[string]any{"status": "open", "nil_value": nil},
		"message":      map[string]any{"content": map[string]any{"length": float64(12)}},
	}
	tests := []struct {
		name   string
		path   string
		want   any
		wantOK bool
	}{
		{"nested path", "conversation.status", "open", true},
		{"deeper nested path", "message.content.length", float64(12), true},
		{"map as value", "conversation", root["conversation"], true},
		{"nil value is found", "conversation.nil_value", nil, true},
		{"missing top-level key", "missing", nil, false},
		{"missing nested key", "conversation.missing", nil, false},
		{"scalar in the middle of path", "conversation.status.value", nil, false},
		{"empty path does not match an absent key", "", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolve(root, tc.path)
			if ok != tc.wantOK {
				t.Fatalf("resolve(%q) found = %v, want %v", tc.path, ok, tc.wantOK)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("resolve(%q) = %#v, want %#v", tc.path, got, tc.want)
			}
		})
	}
}

func TestCompareWorkflowValues(t *testing.T) {
	tests := []struct {
		name string
		a, b any
		op   string
		want bool
	}{
		{"eq numbers as strings", float64(3), "3", "eq", true},
		{"eq strings", "open", "open", "eq", true},
		{"eq mismatch", "open", "closed", "eq", false},
		{"neq mismatch", "open", "closed", "neq", true},
		{"neq equal", "open", "open", "neq", false},
		{"contains is case insensitive", "Hello World", "WORLD", "contains", true},
		{"contains substring", "hello world", "lo wo", "contains", true},
		{"contains missing substring", "hello", "world", "contains", false},
		{"contains in slice uses exact values", []any{"a", "b"}, "b", "contains", true},
		{"contains in slice missing", []any{"a", "b"}, "c", "contains", false},
		{"contains on non-string non-slice", int(3), "3", "contains", false},
		{"in slice", "b", []any{"a", "b"}, "in", true},
		{"not in slice", "c", []any{"a", "b"}, "in", false},
		{"in with non-slice right side", "a", "a,b", "in", false},
		{"gt with mixed numeric types", int(5), float64(3), "gt", true},
		{"gte with numeric string", "5", int64(5), "gte", true},
		{"lt with negative numbers", float64(-2), 0, "lt", true},
		{"lte false", "6", 5, "lte", false},
		{"numeric comparison with invalid left side", "abc", 1, "gt", false},
		{"numeric comparison with invalid right side", 1, "abc", "lt", false},
		{"unsupported operator", "a", "a", "matches", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := compare(tc.a, tc.b, tc.op); got != tc.want {
				t.Fatalf("compare(%#v, %#v, %q) = %v, want %v", tc.a, tc.b, tc.op, got, tc.want)
			}
		})
	}
}

func TestToFloat(t *testing.T) {
	tests := []struct {
		name   string
		in     any
		want   float64
		wantOK bool
	}{
		{"float64", float64(-1.5), -1.5, true},
		{"int", int(7), 7, true},
		{"int64", int64(9), 9, true},
		{"integer string", "42", 42, true},
		{"decimal string", "3.25", 3.25, true},
		{"invalid string", "3x", 0, false},
		{"empty string", "", 0, false},
		{"bool", true, 0, false},
		{"nil", nil, 0, false},
		{"uint is unsupported", uint(5), 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := toFloat(tc.in)
			if got != tc.want || ok != tc.wantOK {
				t.Fatalf("toFloat(%v) = (%v, %v), want (%v, %v)", tc.in, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestValidateDefinitionStructural(t *testing.T) {
	validCondition := pureWorkflowCondition("conversation.status", "eq", `"open"`)
	tests := []struct {
		name           string
		mutate         func(*contract.WorkflowDefinitionInput)
		creating       bool
		wantErr        string
		wantStatus     string
		wantConditions int
	}{
		{
			name:       "valid create defaults status and empty conditions",
			creating:   true,
			wantStatus: "draft",
		},
		{
			name: "valid update preserves status and conditions",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Status = "active"
				in.Conditions = []contract.WorkflowCondition{validCondition}
			},
			wantStatus:     "active",
			wantConditions: 1,
		},
		{
			name: "valid paused update",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Status = "paused"
			},
			wantStatus: "paused",
		},
		{
			name: "blank name",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Name = "  "
			},
			wantErr: "name and description are outside supported limits",
		},
		{
			name: "name too long",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Name = strings.Repeat("a", 161)
			},
			wantErr: "name and description are outside supported limits",
		},
		{
			name: "description too long",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Description = strings.Repeat("a", 1001)
			},
			wantErr: "name and description are outside supported limits",
		},
		{
			name: "unsupported trigger",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.TriggerType = "message.created"
			},
			wantErr: "unsupported trigger_type",
		},
		{
			name: "invalid status",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Status = "archived"
			},
			wantErr: "status must be draft, active or paused",
		},
		{
			name: "too many conditions",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Conditions = make([]contract.WorkflowCondition, 21)
				for i := range in.Conditions {
					in.Conditions[i] = validCondition
				}
			},
			wantErr: "at most 20 conditions are allowed",
		},
		{
			name: "no actions",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Actions = nil
			},
			wantErr: "a workflow must contain between 1 and 10 actions",
		},
		{
			name: "too many actions",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Actions = make([]contract.WorkflowAction, 11)
				for i := range in.Actions {
					in.Actions[i] = pureWorkflowAction("set_priority", `{"priority":3}`)
				}
			},
			wantErr: "a workflow must contain between 1 and 10 actions",
		},
		{
			name: "unsupported condition field",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Conditions = []contract.WorkflowCondition{pureWorkflowCondition("ticket.status", "eq", `"open"`)}
			},
			wantErr: "condition contains an unsupported field, operator or value",
		},
		{
			name: "unsupported condition operator",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Conditions = []contract.WorkflowCondition{pureWorkflowCondition("conversation.status", "matches", `"open"`)}
			},
			wantErr: "condition contains an unsupported field, operator or value",
		},
		{
			name: "condition value is not JSON",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Conditions = []contract.WorkflowCondition{pureWorkflowCondition("conversation.status", "eq", `open`)}
			},
			wantErr: "condition contains an unsupported field, operator or value",
		},
		{
			name: "unsupported action type",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Actions = []contract.WorkflowAction{pureWorkflowAction("delete_ticket", `{}`)}
			},
			wantErr: "action contains an unsupported type or invalid config",
		},
		{
			name: "action config is not JSON",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Actions = []contract.WorkflowAction{pureWorkflowAction("set_priority", `{`)}
			},
			wantErr: "action contains an unsupported type or invalid config",
		},
		{
			name: "action config must be an object",
			mutate: func(in *contract.WorkflowDefinitionInput) {
				in.Actions = []contract.WorkflowAction{pureWorkflowAction("set_priority", `[3]`)}
			},
			wantErr: "action config must be a JSON object",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := pureValidWorkflowInput()
			if tc.mutate != nil {
				tc.mutate(in)
			}
			err := validateDefinition(in, tc.creating)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if in.Name != "Rule" || in.Description != "Description" {
				t.Fatalf("input was not trimmed: %#v", in)
			}
			if in.Status != tc.wantStatus {
				t.Fatalf("status = %q, want %q", in.Status, tc.wantStatus)
			}
			if len(in.Conditions) != tc.wantConditions {
				t.Fatalf("conditions = %d, want %d", len(in.Conditions), tc.wantConditions)
			}
			if in.Conditions == nil {
				t.Fatal("conditions should be initialized to an empty slice")
			}
		})
	}
}

func TestValidateDefinitionActionConfigs(t *testing.T) {
	const teamID = "11111111-2222-3333-4444-555555555555"
	tests := []struct {
		name    string
		action  contract.WorkflowAction
		wantErr string
	}{
		{"set_priority lower bound", pureWorkflowAction("set_priority", `{"priority":0}`), ""},
		{"set_priority upper bound", pureWorkflowAction("set_priority", `{"priority":5}`), ""},
		{"set_priority too large", pureWorkflowAction("set_priority", `{"priority":6}`), "set_priority requires integer priority from 0 to 5"},
		{"set_priority negative", pureWorkflowAction("set_priority", `{"priority":-1}`), "set_priority requires integer priority from 0 to 5"},
		{"set_priority fractional", pureWorkflowAction("set_priority", `{"priority":2.5}`), "set_priority requires integer priority from 0 to 5"},
		{"set_priority wrong type", pureWorkflowAction("set_priority", `{"priority":"3"}`), "set_priority requires integer priority from 0 to 5"},
		{"set_priority missing", pureWorkflowAction("set_priority", `{}`), "set_priority requires integer priority from 0 to 5"},
		{"set_status valid", pureWorkflowAction("set_status", `{"status":"open"}`), ""},
		{"set_status invalid", pureWorkflowAction("set_status", `{"status":"in_progress"}`), "set_status requires a valid status"},
		{"set_handling_mode valid", pureWorkflowAction("set_handling_mode", `{"mode":"ai"}`), ""},
		{"set_handling_mode invalid", pureWorkflowAction("set_handling_mode", `{"mode":"bot"}`), "set_handling_mode requires mode ai or human"},
		{"assign_to_team valid", pureWorkflowAction("assign_to_team", fmt.Sprintf(`{"team_id":%q}`, teamID)), ""},
		{"assign_to_team invalid", pureWorkflowAction("assign_to_team", `{"team_id":"nope"}`), "assign_to_team requires a valid team_id"},
		{"auto_assign without team", pureWorkflowAction("auto_assign", `{}`), ""},
		{"auto_assign with valid team", pureWorkflowAction("auto_assign", fmt.Sprintf(`{"team_id":%q}`, teamID)), ""},
		{"auto_assign with invalid team", pureWorkflowAction("auto_assign", `{"team_id":"nope"}`), "auto_assign team_id must be a UUID"},
		{"add_customer_tag valid", pureWorkflowAction("add_customer_tag", fmt.Sprintf(`{"tag_id":%q}`, uuid.NewString())), ""},
		{"add_customer_tag invalid", pureWorkflowAction("add_customer_tag", `{"tag_id":"nope"}`), "add_customer_tag requires a valid tag_id"},
		{"set_customer_lifecycle valid", pureWorkflowAction("set_customer_lifecycle", `{"stage":"at_risk"}`), ""},
		{"set_customer_lifecycle invalid", pureWorkflowAction("set_customer_lifecycle", `{"stage":"unknown"}`), "set_customer_lifecycle requires a supported customer stage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := pureValidWorkflowInput()
			in.Actions = []contract.WorkflowAction{tc.action}
			err := validateDefinition(in, true)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("validateDefinition() = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tc.wantErr {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
