// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/supportops 定义的 SupportOpsRepo 接口。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SupportOpsRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type SupportOpsRepo struct{}

// NewSupportOpsRepo 构造 supportops 模块的 SupportOpsRepo。
func NewSupportOpsRepo() *SupportOpsRepo { return &SupportOpsRepo{} }

func (r *SupportOpsRepo) GetPresence(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (contract.SupportOpsPresence, error) {
	var out contract.SupportOpsPresence
	err := tx.WithContext(ctx).Table("agent_presence").Select("status,max_concurrent,last_seen_at").Where("tenant_id=? AND user_id=?", tenantID, userID).Scan(&out).Error
	return out, err
}

func (r *SupportOpsRepo) UpdatePresence(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, status string, maxConcurrent int, now time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO agent_presence(tenant_id,user_id,status,max_concurrent,last_seen_at,updated_at)
		VALUES(?,?,?,?,?,?) ON CONFLICT(tenant_id,user_id) DO UPDATE SET status=EXCLUDED.status,max_concurrent=EXCLUDED.max_concurrent,last_seen_at=EXCLUDED.last_seen_at,updated_at=EXCLUDED.updated_at`,
		tenantID, userID, status, maxConcurrent, now, now).Error
}

func (r *SupportOpsRepo) Agents(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]contract.SupportOpsAgentRow, error) {
	var rows []contract.SupportOpsAgentRow
	err := tx.WithContext(ctx).Raw(`
		SELECT u.id,u.email::text AS email,u.display_name,COALESCE(u.avatar,'') AS avatar,u.status,
		       COALESCE(p.status,'away') AS presence,COALESCE(p.max_concurrent,5) AS max_concurrent,
		       (SELECT COUNT(*)::int FROM conversations c
		        WHERE c.tenant_id=u.tenant_id AND c.assigned_user_id=u.id AND c.status IN ('open','pending')) AS active_conversations,
		       (SELECT COUNT(*)::int FROM conversations c
		        WHERE c.tenant_id=u.tenant_id AND c.assigned_user_id=u.id AND c.status='resolved' AND c.updated_at::date=CURRENT_DATE) AS resolved_today,
		       COALESCE(response_metric.avg_seconds,0) AS avg_first_response_seconds
		FROM users u
		LEFT JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
		LEFT JOIN LATERAL (
		  SELECT AVG(EXTRACT(EPOCH FROM (x.first_agent-x.first_customer))) AS avg_seconds
		  FROM (
		    SELECT m.conversation_id,
		      MIN(m.created_at) FILTER (WHERE m.sender_type='customer') AS first_customer,
		      MIN(m.created_at) FILTER (WHERE m.sender_type='agent') AS first_agent
		    FROM messages m
		    JOIN conversations cv ON cv.tenant_id=m.tenant_id AND cv.id=m.conversation_id
		    WHERE m.tenant_id=u.tenant_id AND cv.assigned_user_id=u.id
		    GROUP BY m.conversation_id
		  ) x
		  WHERE x.first_customer IS NOT NULL AND x.first_agent>=x.first_customer
		) response_metric ON true
		WHERE u.tenant_id=? AND u.status='active'
		  AND EXISTS (SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id)
		ORDER BY u.display_name,u.email`, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) Teams(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]contract.SupportOpsTeamRow, error) {
	var rows []contract.SupportOpsTeamRow
	err := tx.WithContext(ctx).Raw(`SELECT t.id,t.name,t.description,t.is_default,COUNT(tm.user_id)::int AS member_count,t.created_at
		FROM support_teams t LEFT JOIN support_team_members tm ON tm.tenant_id=t.tenant_id AND tm.team_id=t.id
		WHERE t.tenant_id=? GROUP BY t.id ORDER BY t.is_default DESC,t.name`, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) CreateTeam(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name, description string) (contract.SupportOpsTeamCreated, error) {
	var out contract.SupportOpsTeamCreated
	err := tx.WithContext(ctx).Raw(`INSERT INTO support_teams(tenant_id,name,description) VALUES(?,?,NULLIF(?,'')) RETURNING id,name,COALESCE(description,'') AS description,is_default,created_at`, tenantID, name, description).Scan(&out).Error
	return out, err
}

func (r *SupportOpsRepo) UpdateTeam(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, name, description string) (int64, error) {
	res := tx.WithContext(ctx).Exec(`UPDATE support_teams SET name=?,description=NULLIF(?,''),updated_at=now() WHERE tenant_id=? AND id=? AND is_default=false`, name, description, tenantID, id)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) ConversationCountForTeam(ctx context.Context, tx *gorm.DB, tenantID, teamID uuid.UUID) (int64, error) {
	var n int64
	err := tx.WithContext(ctx).Table("conversations").Where("tenant_id=? AND team_id=?", tenantID, teamID).Count(&n).Error
	return n, err
}

func (r *SupportOpsRepo) DeleteTeam(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Exec(`DELETE FROM support_teams WHERE tenant_id=? AND id=? AND is_default=false`, tenantID, id)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) TeamMembers(ctx context.Context, tx *gorm.DB, tenantID, teamID uuid.UUID) ([]contract.SupportOpsTeamMemberRow, error) {
	var rows []contract.SupportOpsTeamMemberRow
	err := tx.WithContext(ctx).Raw(`SELECT u.id AS user_id,u.email::text AS email,u.display_name,COALESCE(u.avatar,'') AS avatar,COALESCE(p.status,'away') AS presence,tm.created_at
		FROM support_team_members tm JOIN users u ON u.tenant_id=tm.tenant_id AND u.id=tm.user_id
		LEFT JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
		WHERE tm.tenant_id=? AND tm.team_id=? ORDER BY u.display_name`, tenantID, teamID).Scan(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) ActiveUserCount(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (int64, error) {
	var exists int64
	err := tx.WithContext(ctx).Table("users").Where("tenant_id=? AND id=? AND status='active'", tenantID, userID).Count(&exists).Error
	return exists, err
}

func (r *SupportOpsRepo) AddTeamMember(ctx context.Context, tx *gorm.DB, tenantID, teamID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO support_team_members(tenant_id,team_id,user_id) SELECT ?,id,? FROM support_teams WHERE tenant_id=? AND id=? ON CONFLICT DO NOTHING`, tenantID, userID, tenantID, teamID).Error
}

func (r *SupportOpsRepo) TeamCount(ctx context.Context, tx *gorm.DB, tenantID, teamID uuid.UUID) (int64, error) {
	var n int64
	err := tx.WithContext(ctx).Table("support_teams").Where("tenant_id=? AND id=?", tenantID, teamID).Count(&n).Error
	return n, err
}

func (r *SupportOpsRepo) RemoveTeamMember(ctx context.Context, tx *gorm.DB, tenantID, teamID, userID uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Exec(`DELETE FROM support_team_members WHERE tenant_id=? AND team_id=? AND user_id=?`, tenantID, teamID, userID)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) ListNotes(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) ([]contract.SupportOpsNoteRow, error) {
	var rows []contract.SupportOpsNoteRow
	err := tx.WithContext(ctx).Raw(`SELECT n.id,n.body,n.author_id,u.display_name AS author_name,n.created_at
		FROM conversation_internal_notes n JOIN users u ON u.tenant_id=n.tenant_id AND u.id=n.author_id
		WHERE n.tenant_id=? AND n.conversation_id=? ORDER BY n.created_at DESC LIMIT 100`, tenantID, conversationID).Scan(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) ConversationCount(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var exists int64
	err := tx.WithContext(ctx).Table("conversations").Where("tenant_id=? AND id=?", tenantID, conversationID).Count(&exists).Error
	return exists, err
}

func (r *SupportOpsRepo) CreateNote(ctx context.Context, tx *gorm.DB, tenantID, conversationID, authorID uuid.UUID, body string) (contract.SupportOpsNoteCreated, error) {
	var out contract.SupportOpsNoteCreated
	err := tx.WithContext(ctx).Raw(`INSERT INTO conversation_internal_notes(tenant_id,conversation_id,author_id,body) VALUES(?,?,?,?)
		RETURNING id,body,author_id,created_at`, tenantID, conversationID, authorID, body).Scan(&out).Error
	if err != nil {
		return out, err
	}
	_ = tx.WithContext(ctx).Table("users").Select("display_name").Where("tenant_id=? AND id=?", tenantID, authorID).Scan(&out.AuthorName).Error
	return out, nil
}

func (r *SupportOpsRepo) QuickReplies(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) ([]contract.SupportOpsQuickReplyRow, error) {
	var rows []contract.SupportOpsQuickReplyRow
	err := tx.WithContext(ctx).Raw(`SELECT id,shortcut,title,content,visibility,created_by,created_at FROM quick_replies
		WHERE tenant_id=? AND archived_at IS NULL AND (visibility='team' OR created_by=?) ORDER BY title`, tenantID, userID).Scan(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) CreateQuickReply(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, in contract.SupportOpsQuickReplyInput) (contract.SupportOpsQuickReplyCreated, error) {
	var out contract.SupportOpsQuickReplyCreated
	err := tx.WithContext(ctx).Raw(`INSERT INTO quick_replies(tenant_id,shortcut,title,content,visibility,created_by,updated_by)
		VALUES(?,?,?,?,?,?,?) RETURNING id,shortcut,title,content,visibility`, tenantID, in.Shortcut, in.Title, in.Content, in.Visibility, userID, userID).Scan(&out).Error
	return out, err
}

func (r *SupportOpsRepo) UpdateQuickReply(ctx context.Context, tx *gorm.DB, tenantID, userID, id uuid.UUID, in contract.SupportOpsQuickReplyInput) (int64, error) {
	res := tx.WithContext(ctx).Exec(`UPDATE quick_replies SET shortcut=?,title=?,content=?,visibility=?,updated_by=?,updated_at=now()
		WHERE tenant_id=? AND id=? AND archived_at IS NULL AND (created_by=? OR visibility='team')`, in.Shortcut, in.Title, in.Content, in.Visibility, userID, tenantID, id, userID)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) ArchiveQuickReply(ctx context.Context, tx *gorm.DB, tenantID, userID, id uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Exec(`UPDATE quick_replies SET archived_at=now(),updated_at=now() WHERE tenant_id=? AND id=? AND created_by=? AND archived_at IS NULL`, tenantID, id, userID)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) SLAPolicies(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]contract.SupportOpsSLARow, error) {
	var rows []contract.SupportOpsSLARow
	err := tx.WithContext(ctx).Table("sla_policies").Select("id,name,first_response_seconds,resolution_seconds,enabled,is_default,created_at").Where("tenant_id=?", tenantID).Order("is_default DESC,created_at").Find(&rows).Error
	return rows, err
}

func (r *SupportOpsRepo) ClearDefaultSLA(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec("UPDATE sla_policies SET is_default=false WHERE tenant_id=?", tenantID).Error
}

func (r *SupportOpsRepo) CreateSLA(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, in contract.SupportOpsSLAInput) (contract.SupportOpsSLACreated, error) {
	var out contract.SupportOpsSLACreated
	err := tx.WithContext(ctx).Raw(`INSERT INTO sla_policies(tenant_id,name,first_response_seconds,resolution_seconds,enabled,is_default)
		VALUES(?,?,?,?,?,?) RETURNING id,name,first_response_seconds,resolution_seconds,enabled,is_default`, tenantID, in.Name, in.FirstResponseSeconds, in.ResolutionSeconds, in.Enabled, in.IsDefault).Scan(&out).Error
	return out, err
}

func (r *SupportOpsRepo) UpdateSLA(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, in contract.SupportOpsSLAInput) (int64, error) {
	res := tx.WithContext(ctx).Exec(`UPDATE sla_policies SET name=?,first_response_seconds=?,resolution_seconds=?,enabled=?,is_default=?,updated_at=now() WHERE tenant_id=? AND id=?`, in.Name, in.FirstResponseSeconds, in.ResolutionSeconds, in.Enabled, in.IsDefault, tenantID, id)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) DeleteSLA(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Exec("DELETE FROM sla_policies WHERE tenant_id=? AND id=? AND is_default=false", tenantID, id)
	return res.RowsAffected, res.Error
}

func (r *SupportOpsRepo) Overview(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (contract.SupportOpsOverview, error) {
	var out contract.SupportOpsOverview
	if err := tx.WithContext(ctx).Raw(`SELECT
		COUNT(*) FILTER(WHERE status='open'),
		COUNT(*) FILTER(WHERE status='pending'),
		COUNT(*) FILTER(WHERE status='resolved' AND updated_at::date=CURRENT_DATE),
		COUNT(*) FILTER(WHERE status IN ('open','pending') AND assigned_user_id IS NULL)
		FROM conversations WHERE tenant_id=?`, tenantID).Row().Scan(&out.Open, &out.Pending, &out.ResolvedToday, &out.Unassigned); err != nil {
		return out, err
	}
	if err := tx.WithContext(ctx).Raw(`SELECT COUNT(*) FILTER(WHERE p.status='available'),COUNT(*)
		FROM users u LEFT JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
		WHERE u.tenant_id=? AND u.status='active'
		  AND EXISTS (SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id)`, tenantID).Row().Scan(&out.AvailableAgents, &out.ActiveAgents); err != nil {
		return out, err
	}
	_ = tx.WithContext(ctx).Raw(`WITH policy AS (SELECT first_response_seconds,resolution_seconds FROM sla_policies WHERE tenant_id=? AND enabled AND is_default LIMIT 1),
		first_reply AS (SELECT m.conversation_id,MIN(m.created_at) AS replied_at FROM messages m WHERE m.tenant_id=? AND m.sender_type IN ('agent','ai') GROUP BY m.conversation_id)
		SELECT COUNT(*) FILTER(WHERE (fr.replied_at IS NULL AND now()>c.created_at+make_interval(secs=>p.first_response_seconds))
			OR (c.status NOT IN ('resolved','closed') AND now()>c.created_at+make_interval(secs=>p.resolution_seconds))),
		       COUNT(*) FILTER(WHERE (fr.replied_at IS NULL AND c.created_at+make_interval(secs=>p.first_response_seconds) BETWEEN now() AND now()+interval '15 minutes')
			OR (c.status NOT IN ('resolved','closed') AND c.created_at+make_interval(secs=>p.resolution_seconds) BETWEEN now() AND now()+interval '15 minutes'))
		FROM conversations c CROSS JOIN policy p LEFT JOIN first_reply fr ON fr.conversation_id=c.id
		WHERE c.tenant_id=? AND c.status NOT IN ('resolved','closed')`, tenantID, tenantID, tenantID).Row().Scan(&out.SLABreached, &out.SLAAtRisk)
	_ = tx.WithContext(ctx).Raw(`WITH first_customer AS (SELECT conversation_id,MIN(created_at) AS at FROM messages WHERE tenant_id=? AND sender_type='customer' GROUP BY conversation_id),
		first_agent AS (SELECT conversation_id,MIN(created_at) AS at FROM messages WHERE tenant_id=? AND sender_type IN ('agent','ai') GROUP BY conversation_id)
		SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (a.at-c.at))),0) FROM first_customer c JOIN first_agent a USING(conversation_id) WHERE a.at>=c.at`, tenantID, tenantID).Row().Scan(&out.AvgFirstResponseSeconds)
	return out, nil
}

// LockConversation 用行锁读取会话快照，记录不存在时由调用方按 ErrRecordNotFound 处理。
func (r *SupportOpsRepo) LockConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (contract.SupportOpsConversationSnapshot, error) {
	var conv contract.SupportOpsConversationSnapshot
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Table("conversations").Where("tenant_id=? AND id=?", tenantID, conversationID).Take(&conv).Error
	return conv, err
}

// LockActiveAgent 用行锁校验认领人是否为在职客服。
func (r *SupportOpsRepo) LockActiveAgent(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (contract.SupportOpsAgentSnapshot, error) {
	var agent contract.SupportOpsAgentSnapshot
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Table("users").Select("id").Where("tenant_id=? AND id=? AND status='active'", tenantID, userID).Take(&agent).Error
	return agent, err
}

// LockPresence 用行锁读取在线状态。
func (r *SupportOpsRepo) LockPresence(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (contract.SupportOpsPresenceSnapshot, error) {
	var presence contract.SupportOpsPresenceSnapshot
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Table("agent_presence").Select("status,max_concurrent").Where("tenant_id=? AND user_id=?", tenantID, userID).Take(&presence).Error
	return presence, err
}

func (r *SupportOpsRepo) ActiveConversationCount(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (int64, error) {
	var active int64
	err := tx.WithContext(ctx).Table("conversations").Where("tenant_id=? AND assigned_user_id=? AND status IN ('open','pending')", tenantID, userID).Count(&active).Error
	return active, err
}

func (r *SupportOpsRepo) CloseOpenAssignment(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Exec("UPDATE conversation_assignments SET unassigned_at=? WHERE tenant_id=? AND conversation_id=? AND unassigned_at IS NULL", now, tenantID, conversationID).Error
}

func (r *SupportOpsRepo) InsertAssignment(ctx context.Context, tx *gorm.DB, tenantID, conversationID, agentID, actorID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Exec("INSERT INTO conversation_assignments(tenant_id,conversation_id,agent_id,assigned_by,assigned_at) VALUES(?,?,?,?,?)", tenantID, conversationID, agentID, actorID, now).Error
}

func (r *SupportOpsRepo) UpdateConversationAssignment(ctx context.Context, tx *gorm.DB, tenantID, conversationID, agentID uuid.UUID, teamID *uuid.UUID, now time.Time) error {
	if teamID != nil {
		return tx.WithContext(ctx).Exec(`UPDATE conversations SET assigned_user_id=?,handling_mode='human',team_id=?,updated_at=?,version=version+1 WHERE tenant_id=? AND id=?`, agentID, *teamID, now, tenantID, conversationID).Error
	}
	return tx.WithContext(ctx).Exec(`UPDATE conversations SET assigned_user_id=?,handling_mode='human',updated_at=?,version=version+1 WHERE tenant_id=? AND id=?`, agentID, now, tenantID, conversationID).Error
}

func (r *SupportOpsRepo) InsertConversationEvent(ctx context.Context, tx *gorm.DB, tenantID, conversationID, actorID uuid.UUID, eventType string, payload []byte) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO conversation_events(id,tenant_id,conversation_id,actor_type,actor_id,event_type,payload) VALUES(?,?,?,'agent',?,?,?::jsonb)`, uuid.New(), tenantID, conversationID, actorID, eventType, string(payload)).Error
}

func (r *SupportOpsRepo) InsertOutbox(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, payload []byte, now time.Time) error {
	return tx.WithContext(ctx).Create(&model.OutboxEventModel{ID: uuid.New(), TenantID: tenantID, AggregateType: "conversation", AggregateID: conversationID, EventType: "conversation.assigned", Payload: payload, Status: "pending", AvailableAt: now, CreatedAt: now}).Error
}

// SelectAutoAssignAgent 选择负载最低且有容量的可分配客服。
func (r *SupportOpsRepo) SelectAutoAssignAgent(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, teamID *uuid.UUID) (uuid.UUID, error) {
	var chosen uuid.UUID
	err := tx.WithContext(ctx).Raw(`SELECT u.id FROM users u JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
		WHERE u.tenant_id=? AND u.status='active' AND p.status='available'
		AND (SELECT COUNT(*) FROM conversations x WHERE x.tenant_id=u.tenant_id AND x.assigned_user_id=u.id AND x.status IN ('open','pending')) < p.max_concurrent
		AND (?::uuid IS NULL OR EXISTS(SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id AND tm.team_id=?))
		ORDER BY (SELECT COUNT(*) FROM conversations x WHERE x.tenant_id=u.tenant_id AND x.assigned_user_id=u.id AND x.status IN ('open','pending')),p.updated_at,u.id
		LIMIT 1 FOR UPDATE OF u SKIP LOCKED`, tenantID, teamID, teamID).Scan(&chosen).Error
	return chosen, err
}
