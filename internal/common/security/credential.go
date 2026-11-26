package security

import (
	"crypto/rand"
	"errors"
	"io"
)

// ParseCredentialKey 解析渠道凭据加密密钥，支持 raw / hex / 标准或 Raw base64。
// 错误信息保持渠道凭据格式的历史文案，便于运维按原文排查配置问题。
func ParseCredentialKey(raw string) ([]byte, error) {
	if key, ok := parseKeyBytes(raw); ok {
		return key, nil
	}
	return nil, errors.New("AI_CREDENTIALS_ENCRYPTION_KEY must encode 32 bytes")
}

// EncryptChannelCredential 使用 AES-256-GCM 加密渠道凭据，返回 nonce||ciphertext。
func EncryptChannelCredential(key, plaintext []byte) ([]byte, error) {
	gcm, err := NewGCM(key)
	if err != nil {
		return nil, errors.New("credential encryption key is invalid")
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plaintext, []byte(AADChannelCredential))...), nil
}

// DecryptChannelCredential 解密 nonce||ciphertext 形式的渠道凭据。
func DecryptChannelCredential(key, ciphertext []byte) ([]byte, error) {
	gcm, err := NewGCM(key)
	if err != nil {
		return nil, errors.New("credential encryption key is invalid")
	}
	if len(ciphertext) < gcm.NonceSize()+gcm.Overhead() {
		return nil, errors.New("encrypted channel credential is malformed")
	}
	return gcm.Open(nil, ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():], []byte(AADChannelCredential))
}
