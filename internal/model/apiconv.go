package model

import (
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

// 本文件提供持久层模型到 API 契约值类型的显式转换。
// 转换集中在此处，使 contract 不依赖 internal/model。

// ToAPIBillingPlan 把 BillingPlanModel 转为 API 契约值类型。
func ToAPIBillingPlan(m BillingPlanModel) contract.APIBillingPlan {
	return contract.APIBillingPlan{
		ID:              m.ID,
		Code:            m.Code,
		Name:            m.Name,
		Description:     m.Description,
		Currency:        m.Currency,
		PriceMinor:      m.PriceMinor,
		BillingInterval: m.BillingInterval,
		Limits:          m.Limits,
		Features:        m.Features,
		IsActive:        m.IsActive,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// ToAPIBillingPlans 批量转换 BillingPlanModel。
func ToAPIBillingPlans(items []BillingPlanModel) []contract.APIBillingPlan {
	out := make([]contract.APIBillingPlan, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIBillingPlan(item))
	}
	return out
}

// ToAPIBillingSubscription 把 BillingSubscriptionModel 转为 API 契约值类型。
func ToAPIBillingSubscription(m BillingSubscriptionModel) contract.APIBillingSubscription {
	return contract.APIBillingSubscription{
		ID:                     m.ID,
		TenantID:               m.TenantID,
		PlanID:                 m.PlanID,
		Status:                 m.Status,
		Currency:               m.Currency,
		CurrentPeriodStart:     m.CurrentPeriodStart,
		CurrentPeriodEnd:       m.CurrentPeriodEnd,
		CancelAtPeriodEnd:      m.CancelAtPeriodEnd,
		ExternalCustomerID:     m.ExternalCustomerID,
		ExternalSubscriptionID: m.ExternalSubscriptionID,
		CreatedAt:              m.CreatedAt,
		UpdatedAt:              m.UpdatedAt,
	}
}

// ToAPIBillingSubscriptions 批量转换 BillingSubscriptionModel。
func ToAPIBillingSubscriptions(items []BillingSubscriptionModel) []contract.APIBillingSubscription {
	out := make([]contract.APIBillingSubscription, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIBillingSubscription(item))
	}
	return out
}

// ToAPIChannel 把 ChannelModel 转为 API 契约值类型。
func ToAPIChannel(m ChannelModel) contract.APIChannel {
	return contract.APIChannel{
		ID:             m.ID,
		TenantID:       m.TenantID,
		Name:           m.Name,
		Type:           m.Type,
		PublicKey:      m.PublicKey,
		AllowedOrigins: ToAPIStringArray(m.AllowedOrigins),
		Config:         m.Config,
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// ToAPIChannels 批量转换 ChannelModel。
func ToAPIChannels(items []ChannelModel) []contract.APIChannel {
	out := make([]contract.APIChannel, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIChannel(item))
	}
	return out
}

// ToAPIConversationAssignment 把 ConversationAssignmentModel 转为 API 契约值类型。
func ToAPIConversationAssignment(m ConversationAssignmentModel) contract.APIConversationAssignment {
	return contract.APIConversationAssignment{
		ID:             m.ID,
		TenantID:       m.TenantID,
		ConversationID: m.ConversationID,
		AgentID:        m.AgentID,
		AssignedBy:     m.AssignedBy,
		AssignedAt:     m.AssignedAt,
		UnassignedAt:   m.UnassignedAt,
	}
}

// ToAPIConversationAssignments 批量转换 ConversationAssignmentModel。
func ToAPIConversationAssignments(items []ConversationAssignmentModel) []contract.APIConversationAssignment {
	out := make([]contract.APIConversationAssignment, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIConversationAssignment(item))
	}
	return out
}

// ToAPIConversation 把 ConversationModel 转为 API 契约值类型。
func ToAPIConversation(m ConversationModel) contract.APIConversation {
	return contract.APIConversation{
		ID:             m.ID,
		TenantID:       m.TenantID,
		CustomerID:     m.CustomerID,
		ChannelID:      m.ChannelID,
		Subject:        m.Subject,
		Status:         m.Status,
		HandlingMode:   m.HandlingMode,
		Priority:       m.Priority,
		AssignedUserID: m.AssignedUserID,
		TeamID:         m.TeamID,
		LastMessageAt:  m.LastMessageAt,
		ClosedAt:       m.ClosedAt,
		Version:        m.Version,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// ToAPIConversations 批量转换 ConversationModel。
func ToAPIConversations(items []ConversationModel) []contract.APIConversation {
	out := make([]contract.APIConversation, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIConversation(item))
	}
	return out
}

// ToAPICustomerIdentity 把 CustomerIdentityModel 转为 API 契约值类型。
func ToAPICustomerIdentity(m CustomerIdentityModel) contract.APICustomerIdentity {
	return contract.APICustomerIdentity{
		ID:         m.ID,
		TenantID:   m.TenantID,
		CustomerID: m.CustomerID,
		ChannelID:  m.ChannelID,
		ExternalID: m.ExternalID,
		CreatedAt:  m.CreatedAt,
	}
}

// ToAPICustomerIdentities 批量转换 CustomerIdentityModel。
func ToAPICustomerIdentities(items []CustomerIdentityModel) []contract.APICustomerIdentity {
	out := make([]contract.APICustomerIdentity, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPICustomerIdentity(item))
	}
	return out
}

// ToAPICustomer 把 CustomerModel 转为 API 契约值类型。
func ToAPICustomer(m CustomerModel) contract.APICustomer {
	return contract.APICustomer{
		ID:                 m.ID,
		TenantID:           m.TenantID,
		DisplayName:        m.DisplayName,
		Email:              m.Email,
		Phone:              m.Phone,
		Metadata:           m.Metadata,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
		DeletedAt:          m.DeletedAt,
		LifecycleStage:     m.LifecycleStage,
		LifecycleUpdatedAt: m.LifecycleUpdatedAt,
		OwnerUserID:        m.OwnerUserID,
		LastContactAt:      m.LastContactAt,
	}
}

// ToAPICustomers 批量转换 CustomerModel。
func ToAPICustomers(items []CustomerModel) []contract.APICustomer {
	out := make([]contract.APICustomer, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPICustomer(item))
	}
	return out
}

// ToAPICustomerSegment 把 CustomerSegmentModel 转为 API 契约值类型。
func ToAPICustomerSegment(m CustomerSegmentModel) contract.APICustomerSegment {
	return contract.APICustomerSegment{
		ID:          m.ID,
		TenantID:    m.TenantID,
		Name:        m.Name,
		Description: m.Description,
		Criteria:    m.Criteria,
		CreatedBy:   m.CreatedBy,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   m.DeletedAt,
	}
}

// ToAPICustomerSegments 批量转换 CustomerSegmentModel。
func ToAPICustomerSegments(items []CustomerSegmentModel) []contract.APICustomerSegment {
	out := make([]contract.APICustomerSegment, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPICustomerSegment(item))
	}
	return out
}

// ToAPIDocument 把 DocumentModel 转为 API 契约值类型。
func ToAPIDocument(m DocumentModel) contract.APIDocument {
	return contract.APIDocument{
		ID:              m.ID,
		TenantID:        m.TenantID,
		KnowledgeBaseID: m.KnowledgeBaseID,
		Filename:        m.Filename,
		StorageKey:      m.StorageKey,
		ExtractedText:   m.ExtractedText,
		MimeType:        m.MimeType,
		FileSize:        m.FileSize,
		ChecksumSha256:  m.ChecksumSha256,
		Status:          m.Status,
		ErrorMessage:    m.ErrorMessage,
		Version:         m.Version,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
		DeletedAt:       m.DeletedAt,
	}
}

// ToAPIDocuments 批量转换 DocumentModel。
func ToAPIDocuments(items []DocumentModel) []contract.APIDocument {
	out := make([]contract.APIDocument, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIDocument(item))
	}
	return out
}

// ToAPIDocumentVersion 把 DocumentVersionModel 转为 API 契约值类型。
func ToAPIDocumentVersion(m DocumentVersionModel) contract.APIDocumentVersion {
	return contract.APIDocumentVersion{
		ID:             m.ID,
		TenantID:       m.TenantID,
		DocumentID:     m.DocumentID,
		Version:        m.Version,
		Filename:       m.Filename,
		StorageKey:     m.StorageKey,
		MimeType:       m.MimeType,
		FileSize:       m.FileSize,
		ChecksumSha256: m.ChecksumSha256,
		ExtractedText:  m.ExtractedText,
		CreatedAt:      m.CreatedAt,
	}
}

// ToAPIDocumentVersions 批量转换 DocumentVersionModel。
func ToAPIDocumentVersions(items []DocumentVersionModel) []contract.APIDocumentVersion {
	out := make([]contract.APIDocumentVersion, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIDocumentVersion(item))
	}
	return out
}

// ToAPIKnowledgeBase 把 KnowledgeBaseModel 转为 API 契约值类型。
func ToAPIKnowledgeBase(m KnowledgeBaseModel) contract.APIKnowledgeBase {
	return contract.APIKnowledgeBase{
		ID:                 m.ID,
		TenantID:           m.TenantID,
		Name:               m.Name,
		Description:        m.Description,
		EmbeddingProvider:  m.EmbeddingProvider,
		EmbeddingModel:     m.EmbeddingModel,
		EmbeddingDimension: m.EmbeddingDimension,
		Status:             m.Status,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

// ToAPIKnowledgeBases 批量转换 KnowledgeBaseModel。
func ToAPIKnowledgeBases(items []KnowledgeBaseModel) []contract.APIKnowledgeBase {
	out := make([]contract.APIKnowledgeBase, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIKnowledgeBase(item))
	}
	return out
}

// ToAPIMemberInvitation 把 MemberInvitationModel 转为 API 契约值类型。
func ToAPIMemberInvitation(m MemberInvitationModel) contract.APIMemberInvitation {
	return contract.APIMemberInvitation{
		ID:         m.ID,
		TenantID:   m.TenantID,
		UserID:     m.UserID,
		Email:      m.Email,
		TokenHash:  m.TokenHash,
		InvitedBy:  m.InvitedBy,
		ExpiresAt:  m.ExpiresAt,
		AcceptedAt: m.AcceptedAt,
		RevokedAt:  m.RevokedAt,
		CreatedAt:  m.CreatedAt,
	}
}

// ToAPIMemberInvitations 批量转换 MemberInvitationModel。
func ToAPIMemberInvitations(items []MemberInvitationModel) []contract.APIMemberInvitation {
	out := make([]contract.APIMemberInvitation, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIMemberInvitation(item))
	}
	return out
}

// ToAPIMessageAttachment 把 MessageAttachmentModel 转为 API 契约值类型。
func ToAPIMessageAttachment(m MessageAttachmentModel) contract.APIMessageAttachment {
	return contract.APIMessageAttachment{
		ID:             m.ID,
		TenantID:       m.TenantID,
		MessageID:      m.MessageID,
		StorageKey:     m.StorageKey,
		Filename:       m.Filename,
		MimeType:       m.MimeType,
		FileSize:       m.FileSize,
		ChecksumSha256: m.ChecksumSha256,
		CreatedAt:      m.CreatedAt,
	}
}

// ToAPIMessageAttachments 批量转换 MessageAttachmentModel。
func ToAPIMessageAttachments(items []MessageAttachmentModel) []contract.APIMessageAttachment {
	out := make([]contract.APIMessageAttachment, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIMessageAttachment(item))
	}
	return out
}

// ToAPIMessage 把 MessageModel 转为 API 契约值类型。
func ToAPIMessage(m MessageModel) contract.APIMessage {
	return contract.APIMessage{
		ID:              m.ID,
		TenantID:        m.TenantID,
		ConversationID:  m.ConversationID,
		SenderType:      m.SenderType,
		SenderID:        m.SenderID,
		MessageType:     m.MessageType,
		Content:         m.Content,
		Metadata:        m.Metadata,
		ClientMessageID: m.ClientMessageID,
		SequenceNo:      m.SequenceNo,
		Status:          m.Status,
		CreatedAt:       m.CreatedAt,
	}
}

// ToAPIMessages 批量转换 MessageModel。
func ToAPIMessages(items []MessageModel) []contract.APIMessage {
	out := make([]contract.APIMessage, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIMessage(item))
	}
	return out
}

// ToAPIPromptVersion 把 PromptVersionModel 转为 API 契约值类型。
func ToAPIPromptVersion(m PromptVersionModel) contract.APIPromptVersion {
	return contract.APIPromptVersion{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Name:      m.Name,
		Version:   m.Version,
		Content:   m.Content,
		Variables: m.Variables,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
	}
}

// ToAPIPromptVersions 批量转换 PromptVersionModel。
func ToAPIPromptVersions(items []PromptVersionModel) []contract.APIPromptVersion {
	out := make([]contract.APIPromptVersion, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIPromptVersion(item))
	}
	return out
}

// ToAPIRole 把 RoleModel 转为 API 契约值类型。
func ToAPIRole(m RoleModel) contract.APIRole {
	return contract.APIRole{
		ID:          m.ID,
		TenantID:    m.TenantID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		IsSystem:    m.IsSystem,
		CreatedAt:   m.CreatedAt,
	}
}

// ToAPIRoles 批量转换 RoleModel。
func ToAPIRoles(items []RoleModel) []contract.APIRole {
	out := make([]contract.APIRole, 0, len(items))
	for _, item := range items {
		out = append(out, ToAPIRole(item))
	}
	return out
}

// ToAPIStringArray 把 StringArray 转为 API 契约值类型。
func ToAPIStringArray(a StringArray) contract.APIStringArray {
	if a == nil {
		return nil
	}
	out := make(contract.APIStringArray, len(a))
	copy(out, a)
	return out
}

// FromAPIDocument 把 API 契约值类型还原为持久层模型，供只接受模型的 repo 方法使用。
func FromAPIDocument(a contract.APIDocument) DocumentModel {
	return DocumentModel(a)
}
