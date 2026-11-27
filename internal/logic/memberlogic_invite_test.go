package logic

import (
	"testing"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/model"
)

// 邀请链接的契约：有有效期、可重复使用（MaxUses <= 0 表示不限次数）。
func TestWorkspaceInviteUsable(t *testing.T) {
	now := time.Now().UTC()
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	tests := []struct {
		name string
		link *model.WorkspaceInviteLinkModel
		want bool
	}{
		{
			name: "reusable link with no use limit",
			link: &model.WorkspaceInviteLinkModel{ExpiresAt: future, MaxUses: 0, UsedCount: 0},
			want: true,
		},
		{
			name: "reusable link still usable after many redemptions",
			link: &model.WorkspaceInviteLinkModel{ExpiresAt: future, MaxUses: 0, UsedCount: 100},
			want: true,
		},
		{
			name: "expired link is never usable",
			link: &model.WorkspaceInviteLinkModel{ExpiresAt: past, MaxUses: 0, UsedCount: 0},
			want: false,
		},
		{
			name: "revoked link is never usable",
			link: &model.WorkspaceInviteLinkModel{ExpiresAt: future, RevokedAt: &now, MaxUses: 0},
			want: false,
		},
		{
			name: "one-time link exhausted",
			link: &model.WorkspaceInviteLinkModel{ExpiresAt: future, MaxUses: 1, UsedCount: 1},
			want: false,
		},
		{
			name: "nil link",
			link: nil,
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := workspaceInviteUsable(tc.link); got != tc.want {
				t.Fatalf("workspaceInviteUsable() = %v, want %v", got, tc.want)
			}
		})
	}
}
