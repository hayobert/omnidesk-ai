package model

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestAllModelsHaveUniqueTableNames(t *testing.T) {
	want := []string{
		"accounts", "agent_presence", "ai_model_configs", "ai_runs", "ai_tool_calls", "analytics_saved_reports", "api_keys", "audit_logs",
		"billing_invoice_items", "billing_invoices", "billing_plans", "billing_subscriptions", "billing_usage",
		"channel_deliveries", "channel_integrations", "channel_webhook_events", "channels", "conversation_assignments",
		"conversation_events", "conversation_internal_notes", "conversations", "customer_attributes", "customer_contacts", "customer_followups",
		"customer_identities", "customer_lifecycle_events", "customer_notes", "customer_segment_members", "customer_segments", "customer_tag_relations", "customer_tags", "customer_timeline_events", "customers",
		"document_chunks", "documents", "idempotency_keys", "knowledge_bases", "knowledge_index_jobs",
		"member_invitations", "message_attachments", "messages", "outbox_events", "permissions",
		"prompt_versions", "quick_replies", "refresh_tokens", "role_permissions", "roles", "sla_policies",
		"support_team_members", "support_teams", "tenant_settings", "tenants", "ticket_comments", "ticket_events", "tickets", "usage_records",
		"user_roles", "users", "workflow_definitions", "workflow_run_steps", "workflow_runs", "workspace_invite_links",
	}
	got := make([]string, 0, len(AllModels()))
	seen := make(map[string]bool)
	for _, item := range AllModels() {
		name := item.TableName
		if seen[name] {
			t.Fatalf("duplicate model table name %q", name)
		}
		seen[name] = true
		got = append(got, name)
	}
	sort.Strings(got)
	if len(got) != len(want) {
		t.Fatalf("expected %d models, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("model table mismatch at %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestEveryModelHasSQLReference(t *testing.T) {
	for _, item := range AllModels() {
		path := filepath.Join("..", "..", "migrations", "sqlref", item.TableName+".sql")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("model %q is missing SQL reference %q: %v", item.TableName, path, err)
		}
	}
}
