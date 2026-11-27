// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

const defaultVisitorTTL = 30 * 24 * time.Hour

// ChannelLogic 实现 channel 模块的业务逻辑。
type ChannelLogic struct {
	ctx        context.Context
	repo       *repo.ChannelRepo
	jwtSecret  []byte
	issuer     string
	visitorTTL time.Duration
}

// NewChannelLogic 构造每请求一份的 ChannelLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewChannelLogic(ctx context.Context) *ChannelLogic {
	in := infra.From(ctx)
	visitorTTL := in.Config.VisitorTokenTTL
	if visitorTTL <= 0 {
		visitorTTL = defaultVisitorTTL
	}
	return &ChannelLogic{ctx: ctx, repo: repo.NewChannelRepo(), jwtSecret: []byte(in.Config.JWTSecret), issuer: in.Config.JWTIssuer, visitorTTL: visitorTTL}
}

func (l *ChannelLogic) List() ([]model.ChannelModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, err := l.repo.ListChannels(l.ctx, tx, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list channels", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.ChannelModel{}
	}
	return items, nil
}

func (l *ChannelLogic) Create(actorID uuid.UUID, in contract.ChannelCreateChannelInput, audit contract.ChannelAuditContext) (model.ChannelModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 128 {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidName, "name must be between 1 and 128 characters", http.StatusBadRequest)
	}
	if in.Type != "web" && in.Type != "api" && in.Type != "whatsapp" && in.Type != "telegram" {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidChannelType, "type must be web, api, whatsapp or telegram", http.StatusBadRequest)
	}
	origins, err := validOrigins(in.AllowedOrigins)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeInvalidAllowedOrigins, err.Error(), http.StatusBadRequest, err)
	}
	if in.Type == "web" && len(origins) == 0 {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeOriginRequired, "web channels require at least one allowed origin", http.StatusBadRequest)
	}
	config := in.Config
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	if !json.Valid(config) || len(config) > 16384 {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidChannelConfig, "config must be valid JSON up to 16 KB", http.StatusBadRequest)
	}
	publicKey, err := channelRandomToken("och_", 24)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeTokenGenerationFailed, "could not generate channel public key", http.StatusInternalServerError, err)
	}
	now := time.Now().UTC()
	item := model.ChannelModel{
		ID: uuid.New(), TenantID: tenantID, Name: name, Type: in.Type,
		PublicKey: publicKey, AllowedOrigins: model.StringArray(origins), Config: config,
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.CreateChannel(l.ctx, tx, item); err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create channel", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAuditLog(l.ctx, tx, tenantID, actorID, "channel.created", "channel", item.ID,
		audit.ClientIP, audit.UserAgent, audit.RequestID, `{"type":"`+in.Type+`"}`); err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record channel creation", http.StatusInternalServerError, err)
	}
	return item, nil
}

func (l *ChannelLogic) Update(actorID, id uuid.UUID, in contract.ChannelUpdateChannelInput, audit contract.ChannelAuditContext) (model.ChannelModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.GetChannel(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load channel", http.StatusInternalServerError, err)
	}
	if item == nil {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeChannelNotFound, "channel was not found", http.StatusNotFound)
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || len(name) > 128 {
			return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidName, "name must be between 1 and 128 characters", http.StatusBadRequest)
		}
		updates["name"] = name
	}
	if in.AllowedOrigins != nil {
		origins, err := validOrigins(*in.AllowedOrigins)
		if err != nil {
			return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeInvalidAllowedOrigins, err.Error(), http.StatusBadRequest, err)
		}
		if item.Type == "web" && len(origins) == 0 {
			return model.ChannelModel{}, apperrors.New(apperrors.CodeOriginRequired, "web channels require at least one allowed origin", http.StatusBadRequest)
		}
		updates["allowed_origins"] = model.StringArray(origins)
	}
	if len(in.Config) > 0 {
		if !json.Valid(in.Config) || len(in.Config) > 16384 {
			return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidChannelConfig, "config must be valid JSON up to 16 KB", http.StatusBadRequest)
		}
		updates["config"] = in.Config
	}
	if in.Status != nil {
		if *in.Status != "active" && *in.Status != "disabled" {
			return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidChannelStatus, "status must be active or disabled", http.StatusBadRequest)
		}
		updates["status"] = *in.Status
	}
	if err := l.repo.UpdateChannel(l.ctx, tx, item, updates); err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update channel", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAuditLogWithAction(l.ctx, tx, tenantID, actorID, "channel.updated", "channel", item.ID,
		audit.ClientIP, audit.UserAgent, audit.RequestID, `{}`); err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record channel update", http.StatusInternalServerError, err)
	}
	reloaded, err := l.repo.GetChannel(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload channel", http.StatusInternalServerError, err)
	}
	if reloaded == nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload channel", http.StatusInternalServerError, gorm.ErrRecordNotFound)
	}
	return *reloaded, nil
}

func (l *ChannelLogic) ListAPIKeys() ([]contract.ChannelAPIKeyListItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, err := l.repo.ListAPIKeys(l.ctx, tx, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list API keys", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []contract.ChannelAPIKeyListItem{}
	}
	return items, nil
}

func (l *ChannelLogic) CreateAPIKey(actorID uuid.UUID, in contract.ChannelCreateAPIKeyInput, audit contract.ChannelAuditContext) (contract.ChannelAPIKeyCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 128 {
		return contract.ChannelAPIKeyCreated{}, apperrors.New(apperrors.CodeInvalidName, "name must be between 1 and 128 characters", http.StatusBadRequest)
	}
	if len(in.Scopes) == 0 || len(in.Scopes) > 2 {
		return contract.ChannelAPIKeyCreated{}, apperrors.New(apperrors.CodeInvalidScopes, "select channels:read and/or channels:write", http.StatusBadRequest)
	}
	allowed := map[string]bool{"channels:read": true, "channels:write": true}
	seen := map[string]bool{}
	scopes := make([]string, 0, len(in.Scopes))
	for _, scope := range in.Scopes {
		scope = strings.TrimSpace(scope)
		if !allowed[scope] {
			return contract.ChannelAPIKeyCreated{}, apperrors.New(apperrors.CodeInvalidScopes, "unsupported API key scope", http.StatusBadRequest)
		}
		if !seen[scope] {
			seen[scope] = true
			scopes = append(scopes, scope)
		}
	}
	if in.ExpiresAt != nil && !in.ExpiresAt.After(time.Now().UTC()) {
		return contract.ChannelAPIKeyCreated{}, apperrors.New(apperrors.CodeInvalidExpiry, "expires_at must be in the future", http.StatusBadRequest)
	}
	plain, err := channelRandomToken("odk_", 32)
	if err != nil {
		return contract.ChannelAPIKeyCreated{}, apperrors.Wrap(apperrors.CodeTokenGenerationFailed, "could not generate API key", http.StatusInternalServerError, err)
	}
	now := time.Now().UTC()
	key := model.APIKeyModel{
		ID: uuid.New(), TenantID: tenantID, Name: name,
		KeyPrefix: plain[:12], KeyHash: channelHashSecret(plain), Scopes: model.StringArray(scopes),
		ExpiresAt: in.ExpiresAt, CreatedBy: &actorID, CreatedAt: now,
	}
	if err := l.repo.CreateAPIKey(l.ctx, tx, key); err != nil {
		return contract.ChannelAPIKeyCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create API key", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAuditLogWithAction(l.ctx, tx, tenantID, actorID, "api_key.created", "api_key", key.ID,
		audit.ClientIP, audit.UserAgent, audit.RequestID, `{"scopes":`+mustJSON(scopes)+`}`); err != nil {
		return contract.ChannelAPIKeyCreated{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record API key creation", http.StatusInternalServerError, err)
	}
	return contract.ChannelAPIKeyCreated{
		ID: key.ID, Name: key.Name, KeyPrefix: key.KeyPrefix, Scopes: key.Scopes,
		ExpiresAt: key.ExpiresAt, CreatedAt: key.CreatedAt, APIKey: plain,
	}, nil
}

func (l *ChannelLogic) RevokeAPIKey(actorID, id uuid.UUID, audit contract.ChannelAuditContext) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	now := time.Now().UTC()
	rows, err := l.repo.RevokeAPIKey(l.ctx, tx, tenantID, id, now)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not revoke API key", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		count, err := l.repo.CountAPIKey(l.ctx, tx, tenantID, id)
		if err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not verify API key", http.StatusInternalServerError, err)
		}
		if count == 0 {
			return apperrors.New(apperrors.CodeApiKeyNotFound, "API key was not found", http.StatusNotFound)
		}
		return nil
	}
	if err := l.repo.WriteAuditLogEmptyDetails(l.ctx, tx, tenantID, actorID, "api_key.revoked", "api_key", id,
		audit.ClientIP, audit.UserAgent, audit.RequestID); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record API key revocation", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *ChannelLogic) ResolveAPIKeyForMiddleware(tx *gorm.DB, raw string) (*contract.ChannelResolvedAPIKey, error) {
	hash := channelHashSecret(raw)
	key, err := l.repo.ResolveAPIKey(l.ctx, tx, hash)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeApiKeyLookupFailed, "could not validate API key", http.StatusInternalServerError, err)
	}
	if key == nil || key.APIKeyID == uuid.Nil || key.RevokedAt != nil ||
		(key.ExpiresAt != nil && !key.ExpiresAt.After(time.Now().UTC())) {
		return nil, apperrors.New(apperrors.CodeInvalidApiKey, "API key is invalid, expired or revoked", http.StatusUnauthorized)
	}
	return key, nil
}

func (l *ChannelLogic) TouchAPIKey(tx *gorm.DB, keyID uuid.UUID) {
	_ = l.repo.TouchAPIKey(l.ctx, tx, keyID)
}

func (l *ChannelLogic) LoadAPIChannel(publicKey string) (model.ChannelModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	publicKey = strings.TrimSpace(publicKey)
	if publicKey == "" {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeInvalidChannelKey, "publicKey is required", http.StatusBadRequest)
	}
	channel, err := l.repo.APIChannelByPublicKey(l.ctx, tx, tenantID, publicKey)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load API channel", http.StatusInternalServerError, err)
	}
	if channel == nil {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeApiChannelNotFound, "active API channel was not found", http.StatusNotFound)
	}
	status, err := l.repo.TenantStatus(l.ctx, tx, tenantID)
	if err != nil {
		return model.ChannelModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not validate tenant", http.StatusInternalServerError, err)
	}
	if status != "active" {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeTenantDisabled, "tenant is unavailable", http.StatusForbidden)
	}
	return *channel, nil
}

func (l *ChannelLogic) IngestAPIMessage(channel model.ChannelModel, in contract.ChannelInboundMessageInput) (contract.ChannelIngestResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	externalCustomerID := strings.TrimSpace(in.ExternalCustomerID)
	content := strings.TrimSpace(in.Content)
	if externalCustomerID == "" || len(externalCustomerID) > 255 {
		return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeInvalidExternalCustomerId, "external_customer_id must be 1 to 255 characters", http.StatusBadRequest)
	}
	if content == "" || len(content) > 20000 {
		return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeInvalidContent, "content must be between 1 and 20000 bytes", http.StatusBadRequest)
	}
	clientMessageID := in.ClientMessageID
	if clientMessageID != nil {
		value := strings.TrimSpace(*clientMessageID)
		if value == "" || len(value) > 128 {
			return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeInvalidClientMessageId, "client_message_id must be 1 to 128 characters", http.StatusBadRequest)
		}
		clientMessageID = &value
	}
	displayName := in.DisplayName
	if displayName != nil {
		value := strings.TrimSpace(*displayName)
		if len(value) > 128 {
			return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeInvalidDisplayName, "display_name must be at most 128 characters", http.StatusBadRequest)
		}
		if value == "" {
			displayName = nil
		} else {
			displayName = &value
		}
	}
	email, err := channelNormalizeEmail(in.Email)
	if err != nil {
		return contract.ChannelIngestResult{}, apperrors.Wrap(apperrors.CodeInvalidEmail, "email is invalid", http.StatusBadRequest, err)
	}
	subject := in.Subject
	if subject != nil {
		value := strings.TrimSpace(*subject)
		if len(value) > 255 {
			return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeInvalidSubject, "subject must be at most 255 characters", http.StatusBadRequest)
		}
		if value == "" {
			subject = nil
		} else {
			subject = &value
		}
	}
	customerID, conversationID, err := l.repo.EnsureCustomerConversation(l.ctx, tx, tenantID, channel.ID, externalCustomerID, displayName, email, subject)
	if err != nil {
		return contract.ChannelIngestResult{}, apperrors.Wrap(apperrors.CodeCustomerResolutionFailed, "could not resolve API customer", http.StatusInternalServerError, err)
	}
	result, err := l.repo.PersistInboundMessage(l.ctx, tx, contract.ChannelInboundMessageInput{
		TenantID: tenantID, ChannelID: channel.ID, ConversationID: conversationID,
		CustomerID: customerID, Content: content, ClientMessageID: clientMessageID, ChannelType: "api",
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
		case errors.Is(err, contract.ChannelErrConversationClosed):
			return contract.ChannelIngestResult{}, apperrors.New(apperrors.CodeConversationClosed, "conversation is closed", http.StatusConflict)
		default:
			return contract.ChannelIngestResult{}, apperrors.Wrap(apperrors.CodeMessagePersistFailed, "could not persist API message", http.StatusInternalServerError, err)
		}
	}
	return contract.ChannelIngestResult{
		CustomerID: customerID, ConversationID: conversationID,
		Message: result.Message, Duplicate: result.Duplicate,
	}, nil
}

func (l *ChannelLogic) ListAPIConversationMessages(channelID, conversationID uuid.UUID, after int64, limit int) (contract.ChannelMessageList, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	conv, err := l.repo.ConversationByIDForChannel(l.ctx, tx, tenantID, conversationID, channelID)
	if err != nil {
		return contract.ChannelMessageList{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return contract.ChannelMessageList{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	items, err := l.repo.ListMessagesAfter(l.ctx, tx, tenantID, conversationID, after, limit)
	if err != nil {
		return contract.ChannelMessageList{}, apperrors.Wrap(apperrors.CodeDatabase, "could not list API conversation messages", http.StatusInternalServerError, err)
	}
	return newMessageList(items, after, limit), nil
}

func (l *ChannelLogic) ResolvePublicChannel(db *gorm.DB, publicKey string) (contract.ChannelResolvedChannel, error) {
	channel, err := l.repo.ResolvePublicChannel(l.ctx, db, publicKey)
	if err != nil {
		return contract.ChannelResolvedChannel{}, apperrors.Wrap(apperrors.CodeChannelLookupFailed, "could not resolve web channel", http.StatusInternalServerError, err)
	}
	if channel == nil {
		return contract.ChannelResolvedChannel{}, apperrors.New(apperrors.CodeChannelNotFound, "web channel was not found", http.StatusNotFound)
	}
	if channel.ChannelType != "web" || channel.ChannelStatus != "active" || channel.TenantStatus != "active" {
		return contract.ChannelResolvedChannel{}, apperrors.New(apperrors.CodeChannelDisabled, "web channel is unavailable", http.StatusForbidden)
	}
	return *channel, nil
}

type visitorClaims struct {
	Type           string `json:"typ"`
	TenantID       string `json:"tid"`
	ChannelID      string `json:"cid"`
	CustomerID     string `json:"customer_id"`
	ConversationID string `json:"conversation_id"`
	jwt.RegisteredClaims
}

func (l *ChannelLogic) CreateWebSession(channel contract.ChannelResolvedChannel, displayName, email *string) (contract.ChannelVisitorSession, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if displayName != nil {
		value := strings.TrimSpace(*displayName)
		if len(value) > 128 {
			return contract.ChannelVisitorSession{}, apperrors.New(apperrors.CodeInvalidDisplayName, "display_name must be at most 128 characters", http.StatusBadRequest)
		}
		if value == "" {
			displayName = nil
		} else {
			displayName = &value
		}
	}
	normalizedEmail, err := channelNormalizeEmail(email)
	if err != nil {
		return contract.ChannelVisitorSession{}, apperrors.Wrap(apperrors.CodeInvalidEmail, "email is invalid", http.StatusBadRequest, err)
	}
	externalID, err := channelRandomToken("web:", 24)
	if err != nil {
		return contract.ChannelVisitorSession{}, apperrors.Wrap(apperrors.CodeVisitorIdGenerationFailed, "could not create visitor identity", http.StatusInternalServerError, err)
	}
	customerID, conversationID, err := l.repo.EnsureCustomerConversation(l.ctx, tx, channel.TenantID, channel.ChannelID, externalID, displayName, normalizedEmail, nil)
	if err != nil {
		return contract.ChannelVisitorSession{}, apperrors.Wrap(apperrors.CodeSessionCreateFailed, "could not create visitor session", http.StatusInternalServerError, err)
	}
	now := time.Now().UTC()
	expires := now.Add(l.visitorTTL)
	claims := visitorClaims{
		Type: "visitor", TenantID: channel.TenantID.String(), ChannelID: channel.ChannelID.String(),
		CustomerID: customerID.String(), ConversationID: conversationID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: l.issuer, Subject: customerID.String(),
			Audience:  jwt.ClaimStrings{"omnidesk-web-visitor"},
			ExpiresAt: jwt.NewNumericDate(expires), IssuedAt: jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)), ID: uuid.NewString(),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(l.jwtSecret)
	if err != nil {
		return contract.ChannelVisitorSession{}, apperrors.Wrap(apperrors.CodeTokenIssueFailed, "could not issue visitor token", http.StatusInternalServerError, err)
	}
	return contract.ChannelVisitorSession{
		VisitorID: externalID, CustomerID: customerID, ConversationID: conversationID,
		AccessToken: token, TokenType: "Bearer", ExpiresAt: expires,
	}, nil
}

func (l *ChannelLogic) VerifyVisitorChannel(channelID uuid.UUID) (model.ChannelModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	channel, err := l.repo.ChannelByIDForVisitor(l.ctx, tx, channelID)
	if err != nil || channel == nil {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeChannelDisabled, "visitor channel is unavailable", http.StatusForbidden)
	}
	status, err := l.repo.TenantStatus(l.ctx, tx, channel.TenantID)
	if err != nil || status != "active" {
		return model.ChannelModel{}, apperrors.New(apperrors.CodeTenantDisabled, "tenant is unavailable", http.StatusForbidden)
	}
	return *channel, nil
}

// ChannelRequestVerifier 在 logic 的事务内执行请求级校验（如 Origin、pathKey）。
type ChannelRequestVerifier func(channel model.ChannelModel) error

// CreateWebSessionTx 在租户 RLS 事务中创建访客会话。
func (l *ChannelLogic) CreateWebSessionTx(channel contract.ChannelResolvedChannel, displayName, email *string) (contract.ChannelVisitorSession, error) {
	var session contract.ChannelVisitorSession
	err := WithTenantTx(l.ctx, channel.TenantID,
		"could not start visitor session", "could not commit visitor session",
		func(txCtx context.Context) error {
			result, err := NewChannelLogic(txCtx).CreateWebSession(channel, displayName, email)
			if err == nil {
				session = result
			}
			return err
		})
	return session, err
}

// SendWebMessageTx 在租户 RLS 事务中校验访客渠道并写入消息。
func (l *ChannelLogic) SendWebMessageTx(tenantID, channelID, conversationID, customerID uuid.UUID, content string, clientMessageID *string, verify ChannelRequestVerifier) (contract.ChannelMessageResult, error) {
	var result contract.ChannelMessageResult
	err := WithTenantTx(l.ctx, tenantID,
		"could not start message transaction", "could not commit visitor message",
		func(txCtx context.Context) error {
			txLogic := NewChannelLogic(txCtx)
			channel, err := txLogic.VerifyVisitorChannel(channelID)
			if err != nil {
				return err
			}
			if verify != nil {
				if err := verify(channel); err != nil {
					return err
				}
			}
			result, err = txLogic.SendWebMessage(channelID, conversationID, customerID, content, clientMessageID)
			return err
		})
	return result, err
}

// ListWebMessagesTx 在租户 RLS 事务中校验访客渠道并读取消息。
func (l *ChannelLogic) ListWebMessagesTx(tenantID, channelID, conversationID, customerID uuid.UUID, after int64, limit int, verify ChannelRequestVerifier) (contract.ChannelMessageList, error) {
	var list contract.ChannelMessageList
	err := WithTenantTx(l.ctx, tenantID,
		"could not start message query", "could not commit message query",
		func(txCtx context.Context) error {
			txLogic := NewChannelLogic(txCtx)
			channel, err := txLogic.VerifyVisitorChannel(channelID)
			if err != nil {
				return err
			}
			if verify != nil {
				if err := verify(channel); err != nil {
					return err
				}
			}
			list, err = txLogic.ListWebMessages(channelID, conversationID, customerID, after, limit)
			return err
		})
	return list, err
}

func (l *ChannelLogic) SendWebMessage(channelID, conversationID, customerID uuid.UUID, content string, clientMessageID *string) (contract.ChannelMessageResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	content = strings.TrimSpace(content)
	if content == "" || len(content) > 20000 {
		return contract.ChannelMessageResult{}, apperrors.New(apperrors.CodeInvalidContent, "content must be between 1 and 20000 bytes", http.StatusBadRequest)
	}
	if clientMessageID != nil {
		value := strings.TrimSpace(*clientMessageID)
		if value == "" || len(value) > 128 {
			return contract.ChannelMessageResult{}, apperrors.New(apperrors.CodeInvalidClientMessageId, "client_message_id must be 1 to 128 characters", http.StatusBadRequest)
		}
		clientMessageID = &value
	}
	result, err := l.repo.PersistInboundMessage(l.ctx, tx, contract.ChannelInboundMessageInput{
		TenantID: tenantID, ChannelID: channelID, ConversationID: conversationID,
		CustomerID: customerID, Content: content, ClientMessageID: clientMessageID, ChannelType: "web",
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return contract.ChannelMessageResult{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
		case errors.Is(err, contract.ChannelErrConversationClosed):
			return contract.ChannelMessageResult{}, apperrors.New(apperrors.CodeConversationClosed, "conversation is closed; create a new visitor session", http.StatusConflict)
		default:
			return contract.ChannelMessageResult{}, apperrors.Wrap(apperrors.CodeMessagePersistFailed, "could not persist visitor message", http.StatusInternalServerError, err)
		}
	}
	return result, nil
}

func (l *ChannelLogic) ListWebMessages(channelID, conversationID, customerID uuid.UUID, after int64, limit int) (contract.ChannelMessageList, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	conversation, err := l.repo.ConversationForVisitor(l.ctx, tx, tenantID, conversationID, channelID, customerID)
	if err != nil || conversation == nil {
		return contract.ChannelMessageList{}, apperrors.Wrap(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound, err)
	}
	items, err := l.repo.ListMessagesAfter(l.ctx, tx, tenantID, conversationID, after, limit)
	if err != nil {
		return contract.ChannelMessageList{}, apperrors.Wrap(apperrors.CodeDatabase, "could not read conversation messages", http.StatusInternalServerError, err)
	}
	return newMessageList(items, after, limit), nil
}

func newMessageList(items []model.MessageModel, after int64, limit int) contract.ChannelMessageList {
	if items == nil {
		items = []model.MessageModel{}
	}
	next := after
	if len(items) > 0 {
		next = items[len(items)-1].SequenceNo
	}
	return contract.ChannelMessageList{Items: model.ToAPIMessages(items), NextAfterSequence: next, HasMore: len(items) == limit}
}

func validOrigins(values []string) ([]string, error) {
	if len(values) > 50 {
		return nil, errors.New("at most 50 allowed origins are supported")
	}
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, raw := range values {
		raw = strings.TrimSpace(raw)
		if raw == "*" {
			return nil, errors.New("wildcard origins are not supported; configure explicit website origins")
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") ||
			u.User != nil || u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("invalid origin %q; provide only scheme and host", raw)
		}
		normalized := strings.ToLower(u.Scheme + "://" + u.Host)
		if !seen[normalized] {
			seen[normalized] = true
			out = append(out, normalized)
		}
	}
	return out, nil
}

func channelRandomToken(prefix string, bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

func channelNormalizeEmail(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	value := strings.ToLower(strings.TrimSpace(*raw))
	if value == "" {
		return nil, nil
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value || len(value) > 254 {
		return nil, errors.New("email address is invalid")
	}
	return &value, nil
}

func channelHashSecret(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func mustJSON(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
