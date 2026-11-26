package model

//go:generate go run ../../scripts/genmodels

// ModelEntry 是一个持久化模型及其表名，供模型注册表与代码生成器使用。
type ModelEntry struct {
	TableName string
	Model     any
}

// AllModels 是权威的持久化模型注册表。
// 保持与 internal/model/sql 及 migrations 同步。
func AllModels() []ModelEntry {
	return []ModelEntry{
		{TableName: AccountModel{}.TableName(), Model: AccountModel{}},
		{TableName: AnalyticsSavedReportModel{}.TableName(), Model: AnalyticsSavedReportModel{}},
		{TableName: TenantModel{}.TableName(), Model: TenantModel{}},
		{TableName: TenantSettingsModel{}.TableName(), Model: TenantSettingsModel{}},
		{TableName: UserModel{}.TableName(), Model: UserModel{}},
		{TableName: RoleModel{}.TableName(), Model: RoleModel{}},
		{TableName: PermissionModel{}.TableName(), Model: PermissionModel{}},
		{TableName: MemberInvitationModel{}.TableName(), Model: MemberInvitationModel{}},
		{TableName: WorkspaceInviteLinkModel{}.TableName(), Model: WorkspaceInviteLinkModel{}},
		{TableName: UserRoleModel{}.TableName(), Model: UserRoleModel{}},
		{TableName: RolePermissionModel{}.TableName(), Model: RolePermissionModel{}},
		{TableName: RefreshTokenModel{}.TableName(), Model: RefreshTokenModel{}},
		{TableName: APIKeyModel{}.TableName(), Model: APIKeyModel{}},
		{TableName: ChannelModel{}.TableName(), Model: ChannelModel{}},
		{TableName: CustomerModel{}.TableName(), Model: CustomerModel{}},
		{TableName: CustomerSegmentModel{}.TableName(), Model: CustomerSegmentModel{}},
		{TableName: CustomerSegmentMemberModel{}.TableName(), Model: CustomerSegmentMemberModel{}},
		{TableName: CustomerFollowupModel{}.TableName(), Model: CustomerFollowupModel{}},
		{TableName: CustomerLifecycleEventModel{}.TableName(), Model: CustomerLifecycleEventModel{}},
		{TableName: CustomerIdentityModel{}.TableName(), Model: CustomerIdentityModel{}},
		{TableName: CustomerContactModel{}.TableName(), Model: CustomerContactModel{}},
		{TableName: CustomerTagModel{}.TableName(), Model: CustomerTagModel{}},
		{TableName: CustomerTagRelationModel{}.TableName(), Model: CustomerTagRelationModel{}},
		{TableName: CustomerNoteModel{}.TableName(), Model: CustomerNoteModel{}},
		{TableName: ConversationModel{}.TableName(), Model: ConversationModel{}},
		{TableName: ConversationAssignmentModel{}.TableName(), Model: ConversationAssignmentModel{}},
		{TableName: ConversationEventModel{}.TableName(), Model: ConversationEventModel{}},
		{TableName: MessageModel{}.TableName(), Model: MessageModel{}},
		{TableName: MessageAttachmentModel{}.TableName(), Model: MessageAttachmentModel{}},
		{TableName: AIModelConfigModel{}.TableName(), Model: AIModelConfigModel{}},
		{TableName: SupportTeamModel{}.TableName(), Model: SupportTeamModel{}},
		{TableName: SupportTeamMemberModel{}.TableName(), Model: SupportTeamMemberModel{}},
		{TableName: AgentPresenceModel{}.TableName(), Model: AgentPresenceModel{}},
		{TableName: ConversationInternalNoteModel{}.TableName(), Model: ConversationInternalNoteModel{}},
		{TableName: QuickReplyModel{}.TableName(), Model: QuickReplyModel{}},
		{TableName: SLAPolicyModel{}.TableName(), Model: SLAPolicyModel{}},
		{TableName: PromptVersionModel{}.TableName(), Model: PromptVersionModel{}},
		{TableName: AIRunModel{}.TableName(), Model: AIRunModel{}},
		{TableName: AIToolCallModel{}.TableName(), Model: AIToolCallModel{}},
		{TableName: KnowledgeBaseModel{}.TableName(), Model: KnowledgeBaseModel{}},
		{TableName: DocumentModel{}.TableName(), Model: DocumentModel{}},
		{TableName: DocumentChunkModel{}.TableName(), Model: DocumentChunkModel{}},
		{TableName: AuditLogModel{}.TableName(), Model: AuditLogModel{}},
		{TableName: UsageRecordModel{}.TableName(), Model: UsageRecordModel{}},
		{TableName: IdempotencyKeyModel{}.TableName(), Model: IdempotencyKeyModel{}},
		{TableName: OutboxEventModel{}.TableName(), Model: OutboxEventModel{}},
		{TableName: ChannelIntegrationModel{}.TableName(), Model: ChannelIntegrationModel{}},
		{TableName: ChannelDeliveryModel{}.TableName(), Model: ChannelDeliveryModel{}},
		{TableName: ChannelWebhookEventModel{}.TableName(), Model: ChannelWebhookEventModel{}},
		{TableName: CustomerAttributeModel{}.TableName(), Model: CustomerAttributeModel{}},
		{TableName: CustomerTimelineEventModel{}.TableName(), Model: CustomerTimelineEventModel{}},
		{TableName: TicketModel{}.TableName(), Model: TicketModel{}},
		{TableName: TicketCommentModel{}.TableName(), Model: TicketCommentModel{}},
		{TableName: TicketEventModel{}.TableName(), Model: TicketEventModel{}},
		{TableName: KnowledgeIndexJobModel{}.TableName(), Model: KnowledgeIndexJobModel{}},
		{TableName: WorkflowDefinitionModel{}.TableName(), Model: WorkflowDefinitionModel{}},
		{TableName: WorkflowRunModel{}.TableName(), Model: WorkflowRunModel{}},
		{TableName: WorkflowRunStepModel{}.TableName(), Model: WorkflowRunStepModel{}},
		{TableName: BillingPlanModel{}.TableName(), Model: BillingPlanModel{}},
		{TableName: BillingSubscriptionModel{}.TableName(), Model: BillingSubscriptionModel{}},
		{TableName: BillingUsageModel{}.TableName(), Model: BillingUsageModel{}},
		{TableName: BillingInvoiceModel{}.TableName(), Model: BillingInvoiceModel{}},
		{TableName: BillingInvoiceItemModel{}.TableName(), Model: BillingInvoiceItemModel{}},
	}
}
