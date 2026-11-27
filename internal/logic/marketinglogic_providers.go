// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"gorm.io/gorm"
)

// MarketingSMSConfig 是短信渠道配置；不同服务商字段含义相近，统一存为加密 JSON。
type MarketingSMSConfig struct {
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	SignName        string `json:"sign_name"`
	TemplateCode    string `json:"template_code"`
	Region          string `json:"region"`
	Endpoint        string `json:"endpoint"`
	Sender          string `json:"sender"`
	AppID           string `json:"app_id"`
}

func mergeSMSCredentials(in *contract.MarketingProviderInput, row *contract.MarketingProviderRecord) error {
	var cfg MarketingSMSConfig
	if json.Unmarshal(in.Config, &cfg) != nil {
		return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
	}
	if row == nil {
		return nil
	}
	var old MarketingSMSConfig
	if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
		_ = json.Unmarshal([]byte(plain), &old)
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		cfg.AccessKeyID = old.AccessKeyID
	}
	if strings.TrimSpace(cfg.AccessKeySecret) == "" {
		cfg.AccessKeySecret = old.AccessKeySecret
	}
	if strings.TrimSpace(cfg.AppID) == "" {
		cfg.AppID = old.AppID
	}
	if strings.TrimSpace(cfg.SignName) == "" {
		cfg.SignName = old.SignName
	}
	if strings.TrimSpace(cfg.TemplateCode) == "" {
		cfg.TemplateCode = old.TemplateCode
	}
	if strings.TrimSpace(cfg.Region) == "" {
		cfg.Region = old.Region
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		cfg.Endpoint = old.Endpoint
	}
	if strings.TrimSpace(cfg.Sender) == "" {
		cfg.Sender = old.Sender
	}
	merged, err := json.Marshal(cfg)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400, err)
	}
	in.Config = merged
	return nil
}

func normalizeProviderInput(in *contract.MarketingProviderInput) error {
	in.Channel = strings.ToLower(strings.TrimSpace(in.Channel))
	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if !slices.Contains([]string{"email", "sms"}, in.Channel) || in.Provider == "" || len(in.Provider) > 40 || in.DisplayName == "" || len(in.DisplayName) > 120 || len(in.Config) == 0 || !json.Valid(in.Config) {
		return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
	}
	if in.Channel == "email" {
		if in.Provider != "smtp" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		var cfg MarketingSMTPConfig
		if json.Unmarshal(in.Config, &cfg) != nil || strings.TrimSpace(cfg.Host) == "" || strings.TrimSpace(cfg.Port) == "" || strings.TrimSpace(cfg.From) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
	}
	if in.Channel == "sms" {
		if !slices.Contains([]string{"aliyun", "tencent", "twilio", "custom"}, in.Provider) {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		var cfg MarketingSMSConfig
		if json.Unmarshal(in.Config, &cfg) != nil || strings.TrimSpace(cfg.AccessKeyID) == "" || strings.TrimSpace(cfg.AccessKeySecret) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider != "twilio" && strings.TrimSpace(cfg.SignName) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "twilio" && strings.TrimSpace(cfg.Sender) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "tencent" && strings.TrimSpace(cfg.AppID) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "custom" && strings.TrimSpace(cfg.Endpoint) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
	}
	return nil
}

func (l *MarketingLogic) SaveProvider(in contract.MarketingProviderInput) (contract.MarketingProviderCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := normalizeProviderInput(&in); err != nil {
		return contract.MarketingProviderCreated{}, err
	}
	encrypted, err := encryptProviderConfig(string(in.Config))
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", 503, err)
	}
	now := time.Now().UTC()
	providerID := uuid.New()
	row := map[string]any{
		"id": providerID, "tenant_id": tenantID, "channel": in.Channel, "provider": in.Provider,
		"display_name": in.DisplayName, "config_encrypted": encrypted, "enabled": true, "is_default": false,
		"created_at": now, "updated_at": now,
	}
	if err := l.repo.CreateProvider(l.ctx, tx, row); err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save provider", 500, err)
	}
	return contract.MarketingProviderCreated{ID: providerID, Channel: in.Channel, Provider: in.Provider, DisplayName: in.DisplayName, Enabled: true}, nil
}

// SetProviderDefault 把指定邮件渠道设为默认；传入 false 时清除该租户的默认渠道，回到环境变量兜底。
func (l *MarketingLogic) SetProviderDefault(providerID uuid.UUID, isDefault bool) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	if row.Channel != "email" {
		return apperrors.New(apperrors.CodeInvalidProvider, "only email providers can be default", 400)
	}
	err = scope.DB.Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, scope.TenantID); err != nil {
			return err
		}
		if err := l.repo.ClearDefaultEmailProviders(l.ctx, tx, scope.TenantID); err != nil {
			return err
		}
		if !isDefault {
			return nil
		}
		affected, err := l.repo.MarkProviderDefault(l.ctx, tx, providerID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
		}
		return nil
	})
	if err != nil {
		if _, ok := err.(*apperrors.AppError); ok {
			return err
		}
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update provider", 500, err)
	}
	return nil
}

// ClearProviderDefault 清除当前租户的默认邮件渠道，恢复使用部署环境变量。
func (l *MarketingLogic) ClearProviderDefault() error {
	scope, _ := tenant.FromContext(l.ctx)
	err := scope.DB.Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, scope.TenantID); err != nil {
			return err
		}
		return l.repo.ClearDefaultEmailProviders(l.ctx, tx, scope.TenantID)
	})
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not clear default provider", 500, err)
	}
	return nil
}

// DefaultProvider 返回默认发送配置；未设置默认邮件渠道时由部署环境变量兜底。
func (l *MarketingLogic) DefaultProvider() (contract.MarketingDefaultProvider, error) {
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.FindDefaultEmailProvider(l.ctx, scope.DB, scope.TenantID)
	if err != nil {
		return contract.MarketingDefaultProvider{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load default provider", 500, err)
	}
	out := contract.MarketingDefaultProvider{
		Host:        strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:        strings.TrimSpace(os.Getenv("SMTP_PORT")),
		User:        os.Getenv("SMTP_USER"),
		PasswordSet: os.Getenv("SMTP_PASSWORD") != "",
		From:        strings.TrimSpace(os.Getenv("SMTP_FROM")),
		Active:      row == nil,
	}
	if row != nil {
		out.ProviderID = &row.ID
		out.ProviderName = row.DisplayName
	}
	return out, nil
}

// DeleteProvider 删除一条渠道配置，删除后自动回退到默认渠道或环境变量配置。
func (l *MarketingLogic) DeleteProvider(providerID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	affected, err := l.repo.DeleteProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete provider", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	return nil
}

// ProviderDetail 返回服务商详情，密码等凭据不会回显。
func (l *MarketingLogic) ProviderDetail(providerID uuid.UUID) (contract.MarketingProviderDetail, error) {
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.FindProvider(l.ctx, scope.DB, providerID)
	if err != nil {
		return contract.MarketingProviderDetail{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return contract.MarketingProviderDetail{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	out := contract.MarketingProviderDetail{
		ID: row.ID, Channel: row.Channel, Provider: row.Provider, DisplayName: row.DisplayName,
		Enabled: row.Enabled, IsDefault: row.IsDefault, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
		if row.Channel == "sms" {
			var cfg MarketingSMSConfig
			if json.Unmarshal([]byte(plain), &cfg) == nil {
				out.AccessKey = cfg.AccessKeyID
				out.SecretSet = strings.TrimSpace(cfg.AccessKeySecret) != ""
				out.SMSFrom = cfg.Sender
				if out.SMSFrom == "" {
					out.SMSFrom = cfg.SignName
				}
				out.TemplateCode = cfg.TemplateCode
				out.Region = cfg.Region
				out.Endpoint = cfg.Endpoint
				out.AppID = cfg.AppID
			}
		} else {
			var cfg MarketingSMTPConfig
			if json.Unmarshal([]byte(plain), &cfg) == nil {
				out.Host, out.Port, out.User, out.From = cfg.Host, cfg.Port, cfg.User, cfg.From
				out.PasswordSet = strings.TrimSpace(cfg.Password) != ""
			}
		}
	}
	return out, nil
}

// UpdateProvider 编辑已有服务商配置；密码留空时沿用已保存的凭据。
func (l *MarketingLogic) UpdateProvider(providerID uuid.UUID, in contract.MarketingProviderInput) (contract.MarketingProviderCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	in.Channel, in.Provider = row.Channel, row.Provider
	if row.Channel == "sms" {
		if err := mergeSMSCredentials(&in, row); err != nil {
			return contract.MarketingProviderCreated{}, err
		}
	}
	if err := normalizeProviderInput(&in); err != nil {
		return contract.MarketingProviderCreated{}, err
	}
	config := in.Config
	if row.Channel == "email" {
		var cfg MarketingSMTPConfig
		if json.Unmarshal(in.Config, &cfg) != nil {
			return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if strings.TrimSpace(cfg.Password) == "" {
			if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
				var old MarketingSMTPConfig
				if json.Unmarshal([]byte(plain), &old) == nil {
					cfg.Password = old.Password
				}
			}
		}
		merged, err := json.Marshal(cfg)
		if err != nil {
			return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400, err)
		}
		config = merged
	}
	encrypted, err := encryptProviderConfig(string(config))
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", 503, err)
	}
	// 编辑只改配置内容，默认标记统一由列表操作完成。
	affected, err := l.repo.UpdateProvider(l.ctx, tx, providerID, map[string]any{
		"display_name": in.DisplayName, "config_encrypted": encrypted, "enabled": true, "is_default": row.IsDefault, "updated_at": time.Now().UTC(),
	})
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update provider", 500, err)
	}
	if affected == 0 {
		return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	return contract.MarketingProviderCreated{ID: providerID, Channel: row.Channel, Provider: row.Provider, DisplayName: in.DisplayName, Enabled: true, IsDefault: row.IsDefault}, nil
}

// ---- merged from crypto.go ----

// 与历史实现相同的 AAD 与 base64 编码，保证已有 provider 配置密文格式不变。
var marketingProviderAAD = []byte(security.AADMarketingProvider)

func marketingEncryptionKey() ([]byte, error) {
	return security.ParseAES256Key(os.Getenv("AI_CREDENTIALS_ENCRYPTION_KEY"))
}

func encryptProviderConfig(plain string) (string, error) {
	key, err := marketingEncryptionKey()
	if err != nil {
		return "", err
	}
	out, err := security.EncryptGCM(key, plain, marketingProviderAAD)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

func decryptProviderConfig(encoded string) (string, error) {
	key, err := marketingEncryptionKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	return security.DecryptGCM(key, raw, marketingProviderAAD)
}
